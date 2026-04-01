package client

import (
	"net/http"
	"time"
)

type DoctorClient struct {
	baseURL string
}

func NewDoctorClient(url string) *DoctorClient {
	return &DoctorClient{baseURL: url}
}

func (c *DoctorClient) CheckDoctor(id string) bool {
	client := http.Client{
		Timeout: 3 * time.Second,
	}

	resp, err := client.Get(c.baseURL + "/doctors/" + id)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}
