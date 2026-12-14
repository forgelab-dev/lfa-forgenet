package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// requestTimeout borne chaque envoi : un serveur hors ligne ou derrière un
// pare-feu abandonne vite, sans rien bloquer.
const requestTimeout = 10 * time.Second

// Client parle au point de collecte, en HTTPS seulement.
type Client struct {
	endpoint string
	http     *http.Client
}

// NewClient prépare l'envoi vers endpoint, qui doit être une adresse
// https://. base sert aux tests (certificat du faux point de collecte) ;
// nil prend le client par défaut.
func NewClient(endpoint string, base *http.Client) (*Client, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, fmt.Errorf("adresse du point de collecte : https:// attendu : %q", endpoint)
	}
	hc := &http.Client{}
	if base != nil {
		copied := *base
		hc = &copied
	}
	hc.Timeout = requestTimeout
	// Une redirection pourrait mener le message en clair ou vers un autre
	// destinataire que celui affiché dans Réglages : elle n'est pas suivie.
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{endpoint: u.String(), http: hc}, nil
}

// Endpoint est l'adresse du point de collecte.
func (c *Client) Endpoint() string { return c.endpoint }

// Ping envoie le message quotidien.
func (c *Client) Ping(ctx context.Context, m Message) error {
	return c.send(ctx, http.MethodPost, m)
}

// Forget demande l'effacement de installID côté collecte.
func (c *Client) Forget(ctx context.Context, installID string) error {
	return c.send(ctx, http.MethodDelete, NewForgetMessage(installID))
}

func (c *Client) send(ctx context.Context, method string, body any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	// Rien à lire dans la réponse : on vide un peu pour réutiliser la
	// connexion, sans plus.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<10))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return errors.New("point de collecte : réponse " + resp.Status)
	}
	return nil
}
