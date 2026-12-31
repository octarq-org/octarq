package plugin

type APIPrefixProvider interface {
	APIPrefixes() []string
}
