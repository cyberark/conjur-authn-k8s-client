package authenticator

import (
	"fmt"
	"github.com/cyberark/conjur-authn-k8s-client/pkg/access_token"
	"github.com/cyberark/conjur-authn-k8s-client/pkg/access_token/file"
	"github.com/cyberark/conjur-authn-k8s-client/pkg/authenticator/config"
	jwtAuthenticator "github.com/cyberark/conjur-authn-k8s-client/pkg/authenticator/jwt"
	k8sAuthenticator "github.com/cyberark/conjur-authn-k8s-client/pkg/authenticator/k8s"
	"github.com/cyberark/conjur-authn-k8s-client/pkg/log"
)

// NewAuthenticator creates an instance of the Authenticator interface based on configured authenticator type.
func NewAuthenticator(conf config.Configuration) (Authenticator, error) {
	accessToken, error := newFileAccessToken(conf)
	if error != nil {
		return nil, error
	}
	return getAuthenticator(conf, accessToken)
}

// newFileAccessToken creates the token file writer, replacing the file
// atomically only if the configuration asks for it.
func newFileAccessToken(conf config.Configuration) (*file.AccessToken, error) {
	opts := []file.Option{}
	if conf.GetTokenAtomicWrite() {
		opts = append(opts, file.WithAtomicWrite())
	}
	return file.NewAccessToken(conf.GetTokenFilePath(), opts...)
}

// NewAuthenticatorWithAccessToken creates an instance of the Authenticator interface based on configured authenticator type
// and access token
func NewAuthenticatorWithAccessToken(conf config.Configuration, token access_token.AccessToken) (Authenticator, error) {
	return getAuthenticator(conf, token)
}

func getAuthenticator(conf config.Configuration, token access_token.AccessToken) (Authenticator, error) {
	switch c := conf.(type) {
	case *k8sAuthenticator.Config:
		log.Info(log.CAKC075, k8sAuthenticator.AuthnType)
		return k8sAuthenticator.NewWithAccessToken(*c, token)
	case *jwtAuthenticator.Config:
		log.Info(log.CAKC075, jwtAuthenticator.AuthnType)
		return jwtAuthenticator.NewWithAccessToken(*c, token)
	default:
		return nil, fmt.Errorf(log.CAKC064)
	}
}
