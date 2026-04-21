package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type Auth struct {
	Config      *oauth2.Config
	TokenFile   string
	Token      *oauth2.Token
}

func New(credFile, tokenFile string) (*Auth, error) {
	data, err := os.ReadFile(credFile)
	if err != nil {
		return nil, fmt.Errorf("unable to read credentials: %w", err)
	}

	config, err := google.ConfigFromJSON(data, drive.DriveFileScope)
	if err != nil {
		return nil, fmt.Errorf("unable to parse credentials: %w", err)
	}

	auth := &Auth{
		Config:    config,
		TokenFile: tokenFile,
	}

	token, err := auth.loadToken()
	if err != nil {
		return nil, err
	}
	auth.Token = token

	return auth, nil
}

func NewForInit(credFile, tokenFile string) (*Auth, error) {
	data, err := os.ReadFile(credFile)
	if err != nil {
		return nil, fmt.Errorf("unable to read credentials: %w", err)
	}

	config, err := google.ConfigFromJSON(data, drive.DriveFileScope)
	if err != nil {
		return nil, fmt.Errorf("unable to parse credentials: %w", err)
	}

	return &Auth{
		Config:    config,
		TokenFile: tokenFile,
	}, nil
}

func (a *Auth) loadToken() (*oauth2.Token, error) {
	f, err := os.Open(a.TokenFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("token not found, run 'gdrive-sync init' first")
		}
		return nil, err
	}
	defer f.Close()

	token := &oauth2.Token{}
	if err := json.NewDecoder(f).Decode(token); err != nil {
		return nil, err
	}

	return token, nil
}

func (a *Auth) SaveToken(token *oauth2.Token) error {
	f, err := os.OpenFile(a.TokenFile, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("unable to cache token: %w", err)
	}
	defer f.Close()

	return json.NewEncoder(f).Encode(token)
}

func (a *Auth) GetClient(ctx context.Context) (*drive.Service, error) {
	client := a.Config.Client(ctx, a.Token)

	service, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("unable to create Drive service: %w", err)
	}

	return service, nil
}

func (a *Auth) GetAuthURL() string {
	return a.Config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
}

func (a *Auth) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	token, err := a.Config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("unable to exchange code for token: %w", err)
	}

	if err := a.SaveToken(token); err != nil {
		return nil, err
	}

	a.Token = token
	return token, nil
}