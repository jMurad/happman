package service

import "fmt"

func BuildVless(uuid, host, pub, sid string) string {
	return fmt.Sprintf(
		"vless://%s@%s:443?type=tcp&security=reality&pbk=%s&fp=chrome&sni=google.com&sid=%s#XRAY",
		uuid, host, pub, sid,
	)
}

func BuildHappRouting(uuid, host, pub, sid string) string {
	return fmt.Sprintf(
		"vless://%s@%s:443?type=tcp&security=reality&pbk=%s&fp=chrome&sni=google.com&sid=%s#XRAY",
		uuid, host, pub, sid,
	)

	// "happ://routing/onadd/{base64}"
}
