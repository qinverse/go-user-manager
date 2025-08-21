package idgen

import (
	"github.com/sony/sonyflake"
)

var flake *sonyflake.Sonyflake

func Init() {
	flake = sonyflake.NewSonyflake(sonyflake.Settings{})
}

func GenerateID() (uint64, error) {
	if flake == nil {
		Init()
	}
	return flake.NextID()
}

func MustGenerateID() uint64 {
	id, err := GenerateID()
	if err != nil {
		panic("Failed to generate ID: " + err.Error())
	}
	return id
}
