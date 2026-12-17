package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/url"
)

func syncRecord(base, token, name, ip string) error {
	data, err := request("GET", base+"?type=A&name="+url.QueryEscape(name), token, "", "")
	if err != nil {
		return err
	}
	var list struct {
		Success bool
		Result  []struct {
			ID, Content string
			Proxied     bool
		}
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	if !list.Success || len(list.Result) != 1 || list.Result[0].Proxied || list.Result[0].ID == "" {
		return errors.New("expected exactly one DNS-only A record")
	}
	record := list.Result[0]
	if record.Content == ip {
		return nil
	}
	body, err := json.Marshal(map[string]string{"content": ip})
	if err != nil {
		return err
	}
	data, err = request("PATCH", base+"/"+url.PathEscape(record.ID), token, "", string(body))
	if err != nil {
		return err
	}
	var update struct{ Success bool }
	if json.Unmarshal(data, &update) != nil || !update.Success {
		return errors.New("Cloudflare rejected update")
	}
	slog.Info("updated A record", "name", name, "ip", ip)
	return nil
}
