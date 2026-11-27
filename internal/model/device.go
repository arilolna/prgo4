// Package model містить доменну модель пристрою та правила валідації.
package model

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

// Допустимі стани пристрою.
const (
	StatusOnline      = "online"
	StatusOffline     = "offline"
	StatusMaintenance = "maintenance"
)

// Device — пристрій у реєстрі.
type Device struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IPAddress string    `json:"ip_address"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DeviceInput — тіло запитів POST/PUT (поля, які задає клієнт).
type DeviceInput struct {
	Name      string `json:"name"`
	IPAddress string `json:"ip_address"`
	Type      string `json:"type"`
	Status    string `json:"status"`
}

// Normalize обрізає пробіли та підставляє стан за замовчуванням.
func (in *DeviceInput) Normalize() {
	in.Name = strings.TrimSpace(in.Name)
	in.IPAddress = strings.TrimSpace(in.IPAddress)
	in.Type = strings.TrimSpace(in.Type)
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))
	if in.Status == "" {
		in.Status = StatusOffline
	}
}

// Validate перевіряє обов'язкові поля, формат IP та допустимість стану.
func (in DeviceInput) Validate() error {
	switch {
	case in.Name == "":
		return errors.New("field 'name' is required")
	case in.IPAddress == "":
		return errors.New("field 'ip_address' is required")
	case net.ParseIP(in.IPAddress) == nil:
		return fmt.Errorf("field 'ip_address' is not a valid IP address: %q", in.IPAddress)
	case in.Type == "":
		return errors.New("field 'type' is required")
	}
	switch in.Status {
	case StatusOnline, StatusOffline, StatusMaintenance:
		return nil
	}
	return fmt.Errorf("field 'status' must be one of: %s, %s, %s",
		StatusOnline, StatusOffline, StatusMaintenance)
}

// ToDevice перетворює вхідні дані на пристрій із заданим ID та часом оновлення.
func (in DeviceInput) ToDevice(id string, now time.Time) Device {
	return Device{
		ID:        id,
		Name:      in.Name,
		IPAddress: in.IPAddress,
		Type:      in.Type,
		Status:    in.Status,
		UpdatedAt: now,
	}
}
