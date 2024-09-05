package functions

import (
	"encoding/json"
	"net/http"
)

func GetDataArtists(url string, data any) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(data)
}
