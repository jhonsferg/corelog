package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/oauth2"

	"github.com/jhonsferg/corelog/modules/federation/application/port"
	"github.com/jhonsferg/corelog/modules/federation/domain"
)

const (
	githubAuthURL  = "https://github.com/login/oauth/authorize"
	githubTokenURL = "https://github.com/login/oauth/access_token"
	githubAPI      = "https://api.github.com"
	// githubMaxBody bounds the size of the API answers read.
	githubMaxBody = 1 << 20
)

// githubClient signs in with GitHub. GitHub issues no ID token: the profile comes from its API. Only the primary
// email of the account is used, and only when GitHub marks it verified.
type githubClient struct {
	cfg     oauth2.Config
	api     string
	httpCli *http.Client
}

var _ port.ProviderClient = (*githubClient)(nil)

// GitHub returns the GitHub client.
func GitHub(clientID, clientSecret, redirectURI string) port.ProviderClient {
	return &githubClient{
		cfg: oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURI,
			Scopes:       []string{"read:user", "user:email"},
			Endpoint:     oauth2.Endpoint{AuthURL: githubAuthURL, TokenURL: githubTokenURL},
		},
		api:     githubAPI,
		httpCli: &http.Client{Timeout: 15 * time.Second},
	}
}

// AuthURL returns the authorization URL with the state and the PKCE challenge.
func (c *githubClient) AuthURL(state, _, challenge string) (string, error) {
	return c.cfg.AuthCodeURL(state,
		oauth2.SetAuthURLParam("code_challenge", challenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
	), nil
}

type githubUser struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type githubEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

// Exchange trades the code and reads the account and its emails.
func (c *githubClient) Exchange(ctx context.Context, code, verifier, _ string) (domain.Profile, error) {
	token, err := c.cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return domain.Profile{}, fmt.Errorf("providers: github token exchange: %w", err)
	}
	client := c.cfg.Client(ctx, token)
	client.Timeout = 15 * time.Second

	var user githubUser
	if err := c.getJSON(ctx, client, c.api+"/user", &user); err != nil {
		return domain.Profile{}, err
	}
	if user.ID == 0 {
		return domain.Profile{}, errors.New("providers: github user without id")
	}
	var emails []githubEmail
	if err := c.getJSON(ctx, client, c.api+"/user/emails", &emails); err != nil {
		return domain.Profile{}, err
	}
	var email string
	verified := false
	for _, e := range emails {
		if e.Primary && e.Verified {
			email, verified = e.Email, true
			break
		}
	}
	first, last := splitName(user.Name)
	return domain.Profile{
		Subject:       strconv.FormatInt(user.ID, 10),
		Email:         email,
		EmailVerified: verified,
		FirstName:     first,
		LastName:      last,
	}, nil
}

func (c *githubClient) getJSON(ctx context.Context, client *http.Client, url string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("providers: github %s: %w", url, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, githubMaxBody))
		return fmt.Errorf("providers: github %s answered %d", url, res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, githubMaxBody)).Decode(dst)
}
