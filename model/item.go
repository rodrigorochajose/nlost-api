package model

import (
	"time"

	"gorm.io/gorm"
)

type Item struct {
	gorm.Model
	Image         string
	Name          *string
	Description   *string
	Article       *string
	Plural        *string
	ContainerSize *string
	DecayTo       *string
	Duration      *string
	Floorchange   *string
	RotateTo      *string
	SlotType      *string
	Type          *string
	WalkStack     *string
	WeaponType    *string
	Weight        *string
	Worth         *string
}

type ItemResponse struct {
	Image         string    `json:"image"`
	Name          *string   `json:"name,omitempty"`
	Description   *string   `json:"description,omitempty"`
	Article       *string   `json:"article,omitempty"`
	Plural        *string   `json:"plural,omitempty"`
	ContainerSize *string   `json:"containerSize,omitempty"`
	DecayTo       *string   `json:"decayTo,omitempty"`
	Duration      *string   `json:"duration,omitempty"`
	Floorchange   *string   `json:"floorchange,omitempty"`
	RotateTo      *string   `json:"rotateTo,omitempty"`
	SlotType      *string   `json:"slotType,omitempty"`
	Type          *string   `json:"type,omitempty"`
	WalkStack     *string   `json:"walkStack,omitempty"`
	WeaponType    *string   `json:"weaponType,omitempty"`
	Weight        *string   `json:"weight,omitempty"`
	Worth         *string   `json:"worth,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	DeletedAt     time.Time `json:"deletedAt,omitempty"`
}
