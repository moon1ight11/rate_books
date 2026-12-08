package coverworkerservice

import (
	"encoding/json"
	"io"
)

func jsonDecode(r io.Reader, dst any) error { return json.NewDecoder(r).Decode(dst) }

func replaceHTTP(u string) string {
	if len(u) >= 5 && u[:5] == "http:" {
		return "https:" + u[5:]
	}
	return u
}
