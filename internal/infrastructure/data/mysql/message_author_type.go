package mysql

const (
	messageAuthorTypeUser  uint8 = 1
	messageAuthorTypeAgent uint8 = 2
)

func parseMessageAuthorType(authorType uint8) string {
	switch authorType {
	case messageAuthorTypeUser:
		return "USER"
	case messageAuthorTypeAgent:
		return "AGENT"
	default:
		return ""
	}
}

func formatMessageAuthorType(authorType string) uint8 {
	switch authorType {
	case "USER":
		return messageAuthorTypeUser
	case "AGENT":
		return messageAuthorTypeAgent
	default:
		return 0
	}
}
