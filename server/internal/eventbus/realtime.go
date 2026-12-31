package eventbus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/octarq-org/octarq/server/plugin"
	"github.com/redis/go-redis/v9"
)

const realtimeChannel = "octarq:realtime"

var realtimeTopicPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,119}$`)

type realtimeWire struct {
	Origin   string   `json:"origin"`
	Envelope Envelope `json:"envelope"`
}

type realtimeBroker struct{}

func Realtime() plugin.RealtimeBroker {
	return realtimeBroker{}
}

func (realtimeBroker) Publish(orgID uint, topic string, payload any) error {
	if orgID == 0 {
		return errors.New("eventbus: realtime org id is required")
	}
	topic = strings.TrimSpace(topic)
	if !realtimeTopicPattern.MatchString(topic) {
		return fmt.Errorf("eventbus: invalid realtime topic %q", topic)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("eventbus: marshal realtime payload: %w", err)
	}
	env, ok := normalizeEnvelope(Envelope{OrgID: orgID, Key: topic, Payload: raw})
	if !ok {
		return errors.New("eventbus: realtime envelope is incomplete")
	}

	realtimeMu.Lock()
	client := realtimeRedis
	origin := realtimeOrigin
	realtimeMu.Unlock()

	if client != nil {
		wire, err := json.Marshal(realtimeWire{Origin: origin, Envelope: env})
		if err != nil {
			return fmt.Errorf("eventbus: marshal realtime message: %w", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Publish(ctx, realtimeChannel, wire).Err(); err != nil {
			return fmt.Errorf("eventbus: publish realtime message: %w", err)
		}
	}
	dispatchEnvelope(env)
	return nil
}

var (
	realtimeMu     sync.Mutex
	realtimeRedis  *redis.Client
	realtimePubSub *redis.PubSub
	realtimeCancel context.CancelFunc
	realtimeOrigin string
)

func InitRealtime(redisURL string) error {
	redisURL = strings.TrimSpace(redisURL)
	if redisURL == "" {
		return ShutdownRealtime()
	}
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return fmt.Errorf("eventbus: invalid realtime redis URL: %w", err)
	}
	client := redis.NewClient(opts)
	pingCtx, cancelPing := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelPing()
	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return fmt.Errorf("eventbus: realtime redis ping failed: %w", err)
	}
	ps := client.Subscribe(context.Background(), realtimeChannel)
	recvCtx, cancelRecv := context.WithTimeout(context.Background(), 5*time.Second)
	_, err = ps.Receive(recvCtx)
	cancelRecv()
	if err != nil {
		_ = ps.Close()
		_ = client.Close()
		return fmt.Errorf("eventbus: realtime redis subscribe failed: %w", err)
	}

	realtimeMu.Lock()
	closeRealtimeLocked()
	loopCtx, cancelLoop := context.WithCancel(context.Background())
	origin := spineRandHex(16)
	realtimeRedis = client
	realtimePubSub = ps
	realtimeCancel = cancelLoop
	realtimeOrigin = origin
	realtimeMu.Unlock()
	go consumeRealtime(loopCtx, ps, origin)
	return nil
}

func ShutdownRealtime() error {
	realtimeMu.Lock()
	defer realtimeMu.Unlock()
	return closeRealtimeLocked()
}

func closeRealtimeLocked() error {
	var errs []error
	if realtimeCancel != nil {
		realtimeCancel()
		realtimeCancel = nil
	}
	if realtimePubSub != nil {
		if err := realtimePubSub.Close(); err != nil {
			errs = append(errs, err)
		}
		realtimePubSub = nil
	}
	if realtimeRedis != nil {
		if err := realtimeRedis.Close(); err != nil {
			errs = append(errs, err)
		}
		realtimeRedis = nil
	}
	realtimeOrigin = ""
	return errors.Join(errs...)
}

func consumeRealtime(ctx context.Context, ps *redis.PubSub, origin string) {
	ch := ps.Channel(redis.WithChannelSize(128))
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			var wire realtimeWire
			if err := json.Unmarshal([]byte(msg.Payload), &wire); err != nil {
				continue
			}
			if wire.Origin == origin {
				continue
			}
			env, ok := normalizeEnvelope(wire.Envelope)
			if !ok {
				continue
			}
			dispatchEnvelope(env)
		}
	}
}
