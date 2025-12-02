package main

import "time"

type Machine struct {
    ID           int       `json:"id"`
    UserID       int64     `json:"user_id"`
    PhoneNumber  string    `json:"phone_number"`
    MachineType  string    `json:"machine_type"`
    LocationLat  float64   `json:"location_lat"`
    LocationLon  float64   `json:"location_lon"`
    AcceptsCoins bool      `json:"accepts_coins"`
    AcceptsBills bool      `json:"accepts_bills"`
    Address      string    `json:"address"`
    PhotoURL     string    `json:"photo_url"`
    CreatedAt    time.Time `json:"created_at"`
}

type UserState struct {
    Step         int
    PhoneNumber  string
    MachineType  string
    LocationLat  float64
    LocationLon  float64
    AcceptsCoins bool
    AcceptsBills bool
    Address      string
    PhotoURL     string
}

const (
    StepPhoto = iota
    StepPhone
    StepMachineType
    StepLocation
    StepPayment
    StepAddress
    StepConfirmation
)
