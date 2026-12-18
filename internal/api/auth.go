package api

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"errors"
)

type Session struct{ Email, Access, Refresh string }

func Login(email, password string) (Session, error) {
	var key struct{ PublicKey string }
	if err := request("", "/internal/auth/public-key", nil, &key); err != nil {
		return Session{}, err
	}
	raw, err := base64.StdEncoding.DecodeString(key.PublicKey)
	if err != nil {
		return Session{}, err
	}
	pub, err := x509.ParsePKIXPublicKey(raw)
	if err != nil {
		return Session{}, err
	}
	k, ok := pub.(*rsa.PublicKey)
	if !ok {
		return Session{}, errors.New("Unexpected key type")
	}
	// Match the website's JSEncrypt login protocol over HTTPS.
	enc, err := rsa.EncryptPKCS1v15(rand.Reader, k, []byte(password))
	if err != nil {
		return Session{}, err
	}
	var r result
	err = request("", "/api/auth/login", params{"userName": email, "password": base64.StdEncoding.EncodeToString(enc)}, &r)
	if err == nil && r.Access == "" {
		err = errors.New("Sign-in failed")
	}
	return Session{email, r.Access, r.Refresh}, err
}

func Renew(s Session) (Session, error) {
	var r result
	err := request("", "/api/auth/refresh-token", params{"refresh": s.Refresh}, &r)
	if err != nil {
		return s, err
	}
	if r.Access == "" {
		return s, errors.New("Session expired")
	}
	s.Access = r.Access
	if r.Refresh != "" {
		s.Refresh = r.Refresh
	}
	return s, nil
}
