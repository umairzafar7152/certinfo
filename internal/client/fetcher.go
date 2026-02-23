package client

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

type Fetcher struct {
	Client *http.Client
}

func NewFetcher(timeout time.Duration) *Fetcher {
	return &Fetcher{
		Client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (f *Fetcher) FetchCertificate(daid, cid string) ([]byte, error) {
	url := fmt.Sprintf("https://idetrust.com/daid/%s/cid/%s", daid, cid)

	resp, err := f.Client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch cert: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	return io.ReadAll(resp.Body)
}
