// turns the discord art asset names the daemon sends into image URLs,
// (so the status card can show them)

package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/decbr/better-unbeatable-rpc/daemon/config"
)

var (
	discordAPI = "https://discord.com/api/v10"
	discordCDN = "https://cdn.discordapp.com"

	artMu    sync.Mutex
	artCache = map[string]map[string]string{} // client ID -> asset name -> asset ID
)

// ArtURL is the image URL of a Discord app's art asset, or "" if it can't be found.
func (a *App) ArtURL(clientID, key string) string {
	if clientID == "" {
		clientID = config.DefaultClientID
	}
	artMu.Lock()
	defer artMu.Unlock()
	ids, ok := artCache[clientID]
	if !ok {
		ids = fetchAssets(clientID)
		if ids == nil {
			return "" // not cached, so the next key change tries again
		}
		artCache[clientID] = ids
	}
	if id := ids[key]; id != "" {
		return discordCDN + "/app-assets/" + clientID + "/" + id + ".png"
	}
	return ""
}

func fetchAssets(clientID string) map[string]string {
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Get(discordAPI + "/oauth2/applications/" + clientID + "/assets")
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var assets []struct{ ID, Name string }
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&assets) != nil {
		return nil
	}
	ids := make(map[string]string, len(assets))
	for _, as := range assets {
		ids[as.Name] = as.ID
	}
	return ids
}
