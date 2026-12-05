package chat

import (
	"bytes"
	"net/http"
	"strings"
)

// isCommandCodeModelRefusal reports whether a 403 from CommandCode names the
// model rather than the credential. The provider answers a retired free tier
// ("The free Laguna S 2.1 tier ended on …") and an unknown id
// ("Model/provider not recognized: …") with the same FORBIDDEN envelope a
// rejected key earns, so without this the whole account cools down for a fact
// about one model. The structured code is what separates the two: a plain 403
// body is left to the generic path.
func isCommandCodeModelRefusal(provider string, statusCode int, body []byte) bool {
	if statusCode != http.StatusForbidden {
		return false
	}
	switch resolveProviderAlias(provider) {
	case "commandcode", "cmc":
	default:
		return false
	}
	if !bytes.Contains(body, []byte(`"code"`)) || !bytes.Contains(body, []byte("FORBIDDEN")) {
		return false
	}
	msg := string(body)
	return strings.Contains(msg, "not recognized") || strings.Contains(msg, "tier ended")
}