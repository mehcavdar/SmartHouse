package enums

type Load int

const (
	Refrigerator Load = iota + 1
	WashingMachine
	Television
	Dishwasher
	Microwave      = 5
	Oven           = 6
	CoffeeMaker    = 7
	TeaMaker       = 8
	Countertop     = 9
	Airconditioner = 10
	Combi          = 11
	DeviceCharger  = 12
	Lighting       = 13
)

//go:generate stringer -type=Load
