package auth

type AuthItf interface {
	GetTokens() Tokens
	SaveTokens(tks Tokens)
}

type authData struct {
	acessToken   string
	refreshToken string
}

func (a *authData) getTokens() *Tokens {
	return &Tokens{
		a.acessToken,
		a.refreshToken,
	}
}

func (a *authData) saveTokens(tks Tokens) {
	a.acessToken = tks.AccessToken
	a.refreshToken = tks.RefreshToken
}

// this one should be private
func (a *authData) refreshTokens() error {
	// just udpate the current data
	return nil
}

func (a *authData) revokeTokens() error {
	return nil
}
