package util

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var httpClient *http.Client = &http.Client{Timeout: time.Second * 10}

type minecraftProfile struct {
	UUID     string `json:"id"`
	Username string `json:"name"`
}

func lookupProfile(uuid string) (*minecraftProfile, error) {
	resp, err := httpClient.Get(fmt.Sprintf("https://sessionserver.mojang.com/session/minecraft/profile/%s", url.PathEscape(strings.ReplaceAll(uuid, "-", ""))))

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mojang: unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, err
	}

	var result minecraftProfile

	if err = json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
