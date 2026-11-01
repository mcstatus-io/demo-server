package util

import (
	"main/src/config"
	"math/rand"
	"sync"

	"github.com/google/uuid"
)

var (
	samplePlayers      []config.SamplePlayer = nil
	samplePlayersMutex *sync.RWMutex         = &sync.RWMutex{}
)

func getPlayerCount(random bool, value, min, max int) int {
	if !random || max <= min {
		return value
	}

	return rand.Intn(max-min) + min
}

// GetJavaOnlinePlayerCount returns the amount of online players using values calculated from the config.
func GetJavaOnlinePlayerCount(conf *config.Config) int {
	options := conf.JavaEdition.Options.Players.Online

	return getPlayerCount(options.Random, options.Value, options.Min, options.Max)
}

// GetJavaMaxPlayerCount returns the maximum numbers of players using values calculated from the config.
func GetJavaMaxPlayerCount(conf *config.Config) int {
	options := conf.JavaEdition.Options.Players.Max

	return getPlayerCount(options.Random, options.Value, options.Min, options.Max)
}

// GetBedrockOnlinePlayerCount returns the amount of online players using values calculated from the config.
func GetBedrockOnlinePlayerCount(conf *config.Config) int {
	options := conf.BedrockEdition.Options.Players.Online

	return getPlayerCount(options.Random, options.Value, options.Min, options.Max)
}

// GetBedrockMaxPlayerCount returns the maximum numbers of players using values calculated from the config.
func GetBedrockMaxPlayerCount(conf *config.Config) int {
	options := conf.BedrockEdition.Options.Players.Max

	return getPlayerCount(options.Random, options.Value, options.Min, options.Max)
}

// GetSamplePlayers returns the sample player information about the server.
func GetSamplePlayers() []config.SamplePlayer {
	samplePlayersMutex.RLock()

	defer samplePlayersMutex.RUnlock()

	return samplePlayers
}

// SetSamplePlayers is the initial function called to set the sample players from the config file.
func SetSamplePlayers(players []config.SamplePlayer) {
	samplePlayersMutex.Lock()

	defer samplePlayersMutex.Unlock()

	samplePlayers = players
}

// AddSamplePlayer is called if `config.java_status.add_logins_to_sample_players` is set, and it adds the player attempting to connect to the server to the sample players list, keeping at most `limit` players.
func AddSamplePlayer(playerUUID string, limit int) error {
	profile, err := lookupProfile(playerUUID)

	if err != nil {
		return err
	}

	u, err := uuid.Parse(profile.UUID)

	if err != nil {
		return err
	}

	samplePlayersMutex.Lock()

	defer samplePlayersMutex.Unlock()

	result := []config.SamplePlayer{
		{
			Username: profile.Username,
			UUID:     u.String(),
		},
	}

	for _, player := range samplePlayers {
		if player.UUID != u.String() {
			result = append(result, player)
		}
	}

	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}

	samplePlayers = result

	return nil
}
