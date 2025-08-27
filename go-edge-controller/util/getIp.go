package util

import (
	"fmt"
	"io"
	"net/http"
)

func GetIP() string {
	var res []byte
	resp, err := http.Get("https://ifconfig.me")
	if err != nil {
		fmt.Println("Error:", err)
		return ""
	}
	defer resp.Body.Close()

	res, err = io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error:", err)
		return ""
	}
	return string(res)
}
