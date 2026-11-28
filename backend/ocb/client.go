// Package ocb is a client for the Orange Cat Blacktop racing data API
package ocb

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const baseURL = "https://api.ocblacktop.com/v1"

func get(url string, out any) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("x-api-key", os.Getenv("OCB_API_KEY"))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}

	// ignore error given during closing as there is nothing to do with the err
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ocb api returned %d: %s/%s", resp.StatusCode, url, string(body))
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return err
	}

	return nil
}

func FetchDrivers(sport string) ([]Driver, error) {
	url := fmt.Sprintf("%s/%s/drivers", baseURL, sport)
	var parsed driversResponse

	if err := get(url, &parsed); err != nil {
		return nil, err
	}

	return parsed.Data, nil
}

func FetchSessionResults(sport, eventID, sessionID string) ([]SessionResult, error) {
	url := fmt.Sprintf("%s/%s/events/%s/sessions/%s", baseURL, sport, eventID, sessionID)
	var parsed SessionDetail

	if err := get(url, &parsed); err != nil {
		return nil, err
	}

	return parsed.Results, nil
}

func FetchSeasonEvents(sport string, year int) ([]Event, error) {
	url := fmt.Sprintf("%s/%s/events?year=%d&limit=50", baseURL, sport, year)

	var parsed eventsResponse

	if err := get(url, &parsed); err != nil {
		return nil, err
	}

	return parsed.Data, nil
}

// FetchSeasonDrivers is used to get which driver is on which team currently for the given season
func FetchSeasonDrivers(sport, seasonID string) ([]SeasonDriver, error) {
	url := fmt.Sprintf("%s/%s/seasons/%s/drivers", baseURL, sport, seasonID)
	var drivers []SeasonDriver

	if err := get(url, &drivers); err != nil {
		return nil, err
	}

	return drivers, nil
}

func FetchSeasons(sport string) ([]Season, error) {
	page := 1
	var seasons []Season

	for {

		url := fmt.Sprintf("%s/%s/seasons?page=%d&limit=50", baseURL, sport, page)
		var parsed seasonsResponse

		if err := get(url, &parsed); err != nil {
			return nil, err
		}

		seasons = append(seasons, parsed.Data...)

		if page >= parsed.Meta.TotalPages {
			break
		}
		page++

		// pause inbetween pages to stay under the rate limit
		time.Sleep(1100 * time.Millisecond)
	}

	return seasons, nil
}

func FetchSeasonTeams(sport, seasonID string) ([]SeasonTeam, error) {
	url := fmt.Sprintf("%s/%s/seasons/%s/teams", baseURL, sport, seasonID)
	var teams []SeasonTeam

	if err := get(url, &teams); err != nil {
		return nil, err
	}

	return teams, nil
}
