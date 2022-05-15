package klog

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"gitee.com/klogsdk/klog-go-sdk/credentials"
	"net/http"
	"sort"
	"strings"
)

func signatureV2(req *http.Request, cred *credentials.Credentials) error {
	c, err := cred.Get()
	if err != nil {
		return fmt.Errorf("signatureV2 error, err=%w", err)
	}
	h := hmac.New(sha1.New, []byte(c.SecretAccessKey))

	h.Write([]byte(req.Method))
	h.Write([]byte("\n"))

	if len(req.Header["Content-Md5"]) > 0 {
		h.Write([]byte(req.Header["Content-Md5"][0]))
	}
	h.Write([]byte("\n"))

	if len(req.Header["Content-Type"]) > 0 {
		h.Write([]byte(req.Header["Content-Type"][0]))
	}
	h.Write([]byte("\n"))

	if len(req.Header["Date"]) > 0 {
		h.Write([]byte(req.Header["Date"][0]))
	}
	h.Write([]byte("\n"))

	var kLogHeaderKeys []string
	for k := range req.Header {
		k = strings.ToLower(k)
		if strings.HasPrefix(k, "x-klog") {
			kLogHeaderKeys = append(kLogHeaderKeys, k)
		}
	}
	sort.Strings(kLogHeaderKeys)
	for i := range kLogHeaderKeys {
		h.Write([]byte(kLogHeaderKeys[i]))
		h.Write([]byte(":"))
		h.Write([]byte(req.Header.Get(kLogHeaderKeys[i])))
		h.Write([]byte("\n"))
	}

	h.Write([]byte(req.URL.RequestURI()))
	req.Header.Set("Authorization", "KLOG "+c.AccessKeyID+":"+base64.StdEncoding.EncodeToString(h.Sum(nil)))
	return nil
}
