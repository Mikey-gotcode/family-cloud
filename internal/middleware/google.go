package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"net/http"
)

// GoogleUser represents the key information retrieved from Google's profile endpoint.
type GoogleUser struct {
    GoogleID string `json:"id"`
    Email    string `json:"email"`
    // NEW FIELDS
    Name     string `json:"name"`     // Full name
    Picture  string `json:"picture"`  // Profile picture URL (Avatar)
}
// GoogleOAuth handles the OAuth configuration and flow with Google.
type GoogleOAuth struct {
	config *oauth2.Config
}

// NewGoogleOAuth creates a new GoogleOAuth struct.
func NewGoogleOAuth(clientID, clientSecret, redirectURL string) *GoogleOAuth {
	return &GoogleOAuth{
		config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		},
	}
}

// GetAuthURL returns the URL to redirect the user for the Google login process.
func (g *GoogleOAuth) GetAuthURL(state string) string {
	// 'offline' ensures we get a refresh token for long-term access, if needed.
	return g.config.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

// GetUserInfo exchanges the code for a token and retrieves user profile details.
func (g *GoogleOAuth) GetUserInfo(code string) (*GoogleUser, error) {
    // 1. Exchange the code for a token
    token, err := g.config.Exchange(context.Background(), code)
    if err != nil {
        return nil, fmt.Errorf("code exchange failed: %w", err)
    }

    // 2. Fetch user info using the access token
    // The v2/userinfo endpoint returns the profile data based on 'email' and 'profile' scopes.
    response, err := http.Get("https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + token.AccessToken)
    if err != nil {
        return nil, fmt.Errorf("failed getting user info: %w", err)
    }
    defer response.Body.Close()

    if response.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("failed to retrieve user info, status: %d", response.StatusCode)
    }

    // 3. Decode the user info into the expanded GoogleUser struct
    var googleUser GoogleUser
    if err := json.NewDecoder(response.Body).Decode(&googleUser); err != nil {
        return nil, fmt.Errorf("failed to decode user info: %w", err)
    }

    // Ensure GoogleID is correctly mapped to the 'id' field
    // (The JSON tag `json:"id"` should handle this, but explicit check is good)
    if googleUser.GoogleID == "" {
        return nil, fmt.Errorf("Google ID (sub) not found in user info")
    }
    
    return &googleUser, nil
}


