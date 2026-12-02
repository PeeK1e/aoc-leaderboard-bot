package scrape

import (
	"io"
	"net/http"
)

func Scrape(url string) error {
	c := &http.Client{}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	r, err := c.Do(req)
	if err != nil {
		return err
	}
	defer r.Body.Close()

	d, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}

	if err := saveData(&d); err != nil {
		return err
	}

	return nil
}
