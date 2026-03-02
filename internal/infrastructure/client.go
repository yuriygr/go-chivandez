package infrastructure

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"
)

// NewClient - init new storage
func NewClient(config *Config) *Client {
	tr := &http.Transport{
		MaxIdleConnsPerHost: 1024,
		TLSHandshakeTimeout: 50 * time.Second,
	}
	return &Client{&http.Client{Timeout: 50 * time.Second, Transport: tr}}
}

// Client - Инстанс клиента
type Client struct {
	*http.Client
}

// GetJSON - get JSON
func (c *Client) GetJSON(url string, target interface{}) error {
	req, err := http.NewRequest("GET", url, nil)
	req.Header.Add("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_12_6) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.114 Safari/537.36 Edg/91.0.864.54")
	req.Header.Add("X-Requested-With", "XMLHttpRequest")
	req.Header.Add("Referer", url)
	//req.Header.Set("Cookie", "SSID=AGGsIuzuqNSG4FcUj; HSID=Ail4weQbuep1rklN5; APISID=H-l94Jc0zveIOwqm/A8MOxe6CmYyWNSNs8; SAPISID=ZsRYZKiPA-xNawdr/A4kY6_Qzwvyg6snZM;")

	resp, err := c.Do(req)
	if err != nil {
		return fmt.Errorf("Couldn't crteate request. %+v", err)
	}

	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("Couldn't parse response body. %+v", err)
	}

	return json.NewDecoder(bytes.NewReader(body)).Decode(target)
}

// IsExist - Проверка существования ссылки
func (c *Client) IsExist(url string) error {
	r, err := c.Head(url)
	if err != nil {
		return err
	}

	if r.StatusCode == 404 {
		return errors.New("URL not exist enimore")
	}

	if r.StatusCode == 502 {
		return errors.New("Сервер не отдает нам видео, зачем оно нам?")
	}

	return nil
}
