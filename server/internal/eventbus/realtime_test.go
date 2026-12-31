package eventbus

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestRealtimeBrokerValidatesInputs(t *testing.T) {
	if err := Realtime().Publish(0, "ticket.updated", map[string]any{"id": "t1"}); err == nil {
		t.Fatal("Publish with org 0 succeeded, want an error")
	}
	for _, topic := range []string{"", " ", "bad topic", "bad/topic", strings.Repeat("a", 121)} {
		if err := Realtime().Publish(1, topic, nil); err == nil {
			t.Fatalf("Publish with topic %q succeeded, want an error", topic)
		}
	}
	if err := Realtime().Publish(1, "ticket.updated", make(chan int)); err == nil {
		t.Fatal("Publish with an unmarshalable payload succeeded, want an error")
	}
}

func TestRealtimeBrokerPublishesLocally(t *testing.T) {
	ch, cancel := Subscribe(SubscribeOpts{Keys: []string{"ticket.updated"}})
	defer cancel()

	if err := Realtime().Publish(7, "ticket.updated", map[string]any{"id": "t1", "done": true}); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	select {
	case env := <-ch:
		if env.OrgID != 7 || env.Key != "ticket.updated" || env.ID == "" || env.OccurredAt.IsZero() {
			t.Fatalf("unexpected envelope: %+v", env)
		}
		var payload map[string]any
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			t.Fatalf("payload is not JSON: %v", err)
		}
		if payload["id"] != "t1" || payload["done"] != true {
			t.Fatalf("unexpected payload: %v", payload)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no local event delivered")
	}
}

func TestInitRealtimeRejectsInvalidAndUnreachable(t *testing.T) {
	t.Cleanup(func() { _ = ShutdownRealtime() })
	if err := InitRealtime("://bad"); err == nil || !strings.Contains(err.Error(), "invalid realtime redis URL") {
		t.Fatalf("InitRealtime(://bad) = %v, want invalid URL error", err)
	}
	if err := InitRealtime("redis://127.0.0.1:1/0"); err == nil || !strings.Contains(err.Error(), "realtime redis ping failed") {
		t.Fatalf("InitRealtime(unreachable) = %v, want ping error", err)
	}
	if err := InitRealtime(""); err != nil {
		t.Fatalf("InitRealtime(empty) = %v, want nil", err)
	}
}

func TestInitRealtimeRejectsFailedSubscribe(t *testing.T) {
	t.Cleanup(func() { _ = ShutdownRealtime() })
	fake := startFakePubSub(t)
	fake.setRejectSubscribe(true)
	err := InitRealtime(fake.url)
	if err == nil || !strings.Contains(err.Error(), "realtime redis subscribe failed") {
		t.Fatalf("InitRealtime = %v, want subscribe error", err)
	}
}

func TestRealtimeRedisReplicatesAndIgnoresOwnEcho(t *testing.T) {
	t.Cleanup(func() { _ = ShutdownRealtime() })
	fake := startFakePubSub(t)
	if err := InitRealtime(fake.url); err != nil {
		t.Fatalf("InitRealtime: %v", err)
	}
	ch, cancel := Subscribe(SubscribeOpts{Keys: []string{"job.progress"}})
	defer cancel()

	if err := Realtime().Publish(9, "job.progress", map[string]any{"percent": 40}); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	first := awaitEnvelope(t, ch)
	if first.OrgID != 9 || first.Key != "job.progress" || !strings.Contains(string(first.Payload), "40") {
		t.Fatalf("unexpected first event: %+v", first)
	}
	if !fake.waitForDeliveries(1, 2*time.Second) {
		t.Fatal("fake Redis did not receive the published message")
	}
	time.Sleep(50 * time.Millisecond)
	select {
	case dup := <-ch:
		t.Fatalf("local event was delivered twice: %+v", dup)
	default:
	}

	remote, err := redis.ParseURL(fake.url)
	if err != nil {
		t.Fatalf("parse fake URL: %v", err)
	}
	remoteClient := redis.NewClient(remote)
	defer remoteClient.Close()
	raw, _ := json.Marshal(realtimeWire{Origin: "remote-replica", Envelope: Envelope{
		ID: "remote-1", OrgID: 9, Key: "job.progress", Payload: json.RawMessage(`{"percent":80}`),
	}})
	if err := remoteClient.Publish(context.Background(), realtimeChannel, raw).Err(); err != nil {
		t.Fatalf("remote publish: %v", err)
	}
	second := awaitEnvelope(t, ch)
	if second.ID != "remote-1" || second.OrgID != 9 || !strings.Contains(string(second.Payload), "80") {
		t.Fatalf("unexpected remote event: %+v", second)
	}
}

func TestRealtimeRedisSkipsMalformedAndIncompleteMessages(t *testing.T) {
	t.Cleanup(func() { _ = ShutdownRealtime() })
	fake := startFakePubSub(t)
	if err := InitRealtime(fake.url); err != nil {
		t.Fatalf("InitRealtime: %v", err)
	}
	ch, cancel := Subscribe(SubscribeOpts{Keys: []string{"job.progress"}})
	defer cancel()
	remote, err := redis.ParseURL(fake.url)
	if err != nil {
		t.Fatalf("parse fake URL: %v", err)
	}
	remoteClient := redis.NewClient(remote)
	defer remoteClient.Close()
	ctx := context.Background()
	emptyWire, _ := json.Marshal(realtimeWire{Origin: "remote", Envelope: Envelope{OrgID: 0, Key: "job.progress"}})
	validWire, _ := json.Marshal(realtimeWire{Origin: "remote", Envelope: Envelope{OrgID: 3, Key: "job.progress", ID: "ok", Payload: json.RawMessage(`{"n":1}`)}})
	for _, payload := range []any{"not-json", string(emptyWire), string(validWire)} {
		if err := remoteClient.Publish(ctx, realtimeChannel, payload).Err(); err != nil {
			t.Fatalf("remote publish: %v", err)
		}
	}
	if env := awaitEnvelope(t, ch); env.ID != "ok" || env.OrgID != 3 {
		t.Fatalf("unexpected event: %+v", env)
	}
	select {
	case extra := <-ch:
		t.Fatalf("unexpected extra event: %+v", extra)
	default:
	}
}

func TestRealtimeRedisPublishFailureDoesNotDeliverLocally(t *testing.T) {
	t.Cleanup(func() { _ = ShutdownRealtime() })
	fake := startFakePubSub(t)
	if err := InitRealtime(fake.url); err != nil {
		t.Fatalf("InitRealtime: %v", err)
	}
	fake.setFailPublish(true)
	ch, cancel := Subscribe(SubscribeOpts{Keys: []string{"job.progress"}})
	defer cancel()
	err := Realtime().Publish(4, "job.progress", map[string]any{"percent": 10})
	if err == nil || !strings.Contains(err.Error(), "publish realtime message") {
		t.Fatalf("Publish = %v, want publish error", err)
	}
	select {
	case env := <-ch:
		t.Fatalf("event was delivered despite the publish failure: %+v", env)
	default:
	}
}

func awaitEnvelope(t *testing.T, ch <-chan Envelope) Envelope {
	t.Helper()
	select {
	case env := <-ch:
		return env
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for realtime event")
		return Envelope{}
	}
}

type fakePubSub struct {
	t           *testing.T
	url         string
	ln          net.Listener
	mu          sync.Mutex
	conns       map[*fakePubSubConn]struct{}
	deliveries  int
	rejectSub   bool
	failPublish bool
	closeOnce   sync.Once
}

type fakePubSubConn struct {
	fake   *fakePubSub
	conn   net.Conn
	w      *bufio.Writer
	mu     sync.Mutex
	proto3 bool
	subs   map[string]bool
}

func startFakePubSub(t *testing.T) *fakePubSub {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	f := &fakePubSub{t: t, url: fmt.Sprintf("redis://%s/0", ln.Addr().String()), ln: ln, conns: make(map[*fakePubSubConn]struct{})}
	go f.serve()
	t.Cleanup(f.close)
	return f
}

func (f *fakePubSub) close() {
	f.closeOnce.Do(func() {
		_ = f.ln.Close()
		f.mu.Lock()
		for c := range f.conns {
			_ = c.conn.Close()
		}
		f.mu.Unlock()
	})
}

func (f *fakePubSub) setRejectSubscribe(v bool) {
	f.mu.Lock()
	f.rejectSub = v
	f.mu.Unlock()
}

func (f *fakePubSub) setFailPublish(v bool) {
	f.mu.Lock()
	f.failPublish = v
	f.mu.Unlock()
}

func (f *fakePubSub) waitForDeliveries(n int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		f.mu.Lock()
		got := f.deliveries
		f.mu.Unlock()
		if got >= n {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return false
}

func (f *fakePubSub) serve() {
	for {
		conn, err := f.ln.Accept()
		if err != nil {
			return
		}
		fc := &fakePubSubConn{fake: f, conn: conn, w: bufio.NewWriter(conn), subs: make(map[string]bool)}
		f.mu.Lock()
		f.conns[fc] = struct{}{}
		f.mu.Unlock()
		go fc.serve()
	}
}

func (c *fakePubSubConn) serve() {
	defer func() {
		_ = c.conn.Close()
		c.fake.mu.Lock()
		delete(c.fake.conns, c)
		c.fake.mu.Unlock()
	}()
	r := bufio.NewReader(c.conn)
	for {
		args, err := readRESPArray(r)
		if err != nil {
			if err != io.EOF {
				c.writeString("-ERR protocol error\r\n")
			}
			return
		}
		if len(args) == 0 {
			continue
		}
		cmd := strings.ToUpper(args[0])
		switch cmd {
		case "HELLO":
			c.mu.Lock()
			c.proto3 = true
			c.mu.Unlock()
			c.writeString("%0\r\n")
		case "PING":
			c.writeString("+PONG\r\n")
		case "CLIENT", "SELECT":
			c.writeString("+OK\r\n")
		case "SUBSCRIBE":
			c.fake.mu.Lock()
			reject := c.fake.rejectSub
			c.fake.mu.Unlock()
			if reject {
				c.writeString("-ERR subscribe disabled\r\n")
				continue
			}
			for i := 1; i < len(args); i++ {
				c.mu.Lock()
				c.subs[args[i]] = true
				prefix := "*"
				if c.proto3 {
					prefix = ">"
				}
				c.writeLocked(prefix + "3\r\n$9\r\nsubscribe\r\n" + bulk(args[i]) + ":1\r\n")
				c.mu.Unlock()
			}
		case "UNSUBSCRIBE":
			c.writeString("*2\r\n$11\r\nunsubscribe\r\n$-1\r\n")
		case "PUBLISH":
			if len(args) < 3 {
				c.writeString("-ERR wrong number of arguments\r\n")
				continue
			}
			c.fake.mu.Lock()
			fail := c.fake.failPublish
			delivered := 0
			if !fail {
				for other := range c.fake.conns {
					other.mu.Lock()
					subscribed := other.subs[args[1]]
					prefix := "*"
					if other.proto3 {
						prefix = ">"
					}
					if subscribed {
						other.writeLocked(prefix + "3\r\n$7\r\nmessage\r\n" + bulk(args[1]) + bulk(args[2]))
						c.fake.deliveries++
						delivered++
					}
					other.mu.Unlock()
				}
			}
			c.fake.mu.Unlock()
			if fail {
				c.writeString("-ERR publish disabled\r\n")
				continue
			}
			c.writeString(":" + strconv.Itoa(delivered) + "\r\n")
		default:
			c.writeString("+OK\r\n")
		}
	}
}

func (c *fakePubSubConn) writeString(s string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.writeLocked(s)
}

func (c *fakePubSubConn) writeLocked(s string) {
	_, _ = c.w.WriteString(s)
	_ = c.w.Flush()
}

func bulk(s string) string {
	return "$" + strconv.Itoa(len(s)) + "\r\n" + s + "\r\n"
}

func readRESPArray(r *bufio.Reader) ([]string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
	if !strings.HasPrefix(line, "*") {
		return nil, fmt.Errorf("unexpected RESP line %q", line)
	}
	n, err := strconv.Atoi(line[1:])
	if err != nil {
		return nil, err
	}
	args := make([]string, 0, n)
	for i := 0; i < n; i++ {
		header, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		header = strings.TrimSuffix(strings.TrimSuffix(header, "\n"), "\r")
		if !strings.HasPrefix(header, "$") {
			return nil, fmt.Errorf("unexpected RESP bulk %q", header)
		}
		size, err := strconv.Atoi(header[1:])
		if err != nil {
			return nil, err
		}
		buf := make([]byte, size+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		args = append(args, string(buf[:size]))
	}
	return args, nil
}
