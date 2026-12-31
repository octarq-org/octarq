package plugin

type RealtimeBroker interface {
	Publish(orgID uint, topic string, payload any) error
}
