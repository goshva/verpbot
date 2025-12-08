package models

import (
    "time"
)

const (
    StepPhoto = iota
    StepPhone
    StepMachineType
    StepLocation
    StepPayment
    StepAddress
    StepConfirmation
    StepCallNotes
)

type UserState struct {
    Step          int
    PhoneNumber   string
    MachineType   string
    LocationLat   float64
    LocationLon   float64
    AcceptsCoins  bool
    AcceptsBills  bool
    Address       string
    PhotoURL      string
    Notes         string
    TempData      string
}

type AdminState struct {
    CurrentPage       int
    CurrentMachineID  int
    Action            string
}

type Machine struct {
    ID            int
    UserID        int64
    PhoneNumber   string
    MachineType   string
    LocationLat   float64
    LocationLon   float64
    AcceptsCoins  bool
    AcceptsBills  bool
    Address       string
    PhotoURL      string
    IsActive      bool
    CreatedAt     time.Time
    Notes         string
}

type MachineStats struct {
    TotalMachines     int64
    TotalByUser       int64
    FirstMachineDate  time.Time
    LastMachineDate   time.Time
    ByMachineType     map[string]int64
    ByPaymentType     map[string]int64
    RecentMachines    []Machine
}

var AdminUsers = map[int64]bool{
    190404167: true,
    5163211996: true,
}
