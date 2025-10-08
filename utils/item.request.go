package utils

import "fmt"

type CreateItemRequest struct {
	Image         string  `json:"image"`
	Name          *string `json:"name"`
	Description   *string `json:"description"`
	Article       *string `json:"article"`
	Plural        *string `json:"plural"`
	ContainerSize *string `json:"containerSize"`
	DecayTo       *string `json:"decayTo"`
	Duration      *string `json:"duration"`
	Floorchange   *string `json:"floorchange"`
	RotateTo      *string `json:"rotateTo"`
	SlotType      *string `json:"slotType"`
	Type          *string `json:"type"`
	WalkStack     *string `json:"walkStack"`
	WeaponType    *string `json:"weaponType"`
	Weight        *string `json:"weight"`
	Worth         *string `json:"worth"`
}

func (r *CreateItemRequest) Validate() error {
	if r.Image == "" {
		return errParamIsRequired("image", "string")
	}

	return nil
}

type UpdateItemRequest struct {
	Image         *string `json:"image"`
	Name          *string `json:"name"`
	Description   *string `json:"description"`
	Article       *string `json:"article"`
	Plural        *string `json:"plural"`
	ContainerSize *string `json:"containerSize"`
	DecayTo       *string `json:"decayTo"`
	Duration      *string `json:"duration"`
	Floorchange   *string `json:"floorchange"`
	RotateTo      *string `json:"rotateTo"`
	SlotType      *string `json:"slotType"`
	Type          *string `json:"type"`
	WalkStack     *string `json:"walkStack"`
	WeaponType    *string `json:"weaponType"`
	Weight        *string `json:"weight"`
	Worth         *string `json:"worth"`
}

func (r *UpdateItemRequest) Validate() error {
	if r.Image == nil &&
		r.Name == nil &&
		r.Description == nil &&
		r.Article == nil &&
		r.Plural == nil &&
		r.ContainerSize == nil &&
		r.DecayTo == nil &&
		r.Duration == nil &&
		r.Floorchange == nil &&
		r.RotateTo == nil &&
		r.SlotType == nil &&
		r.Type == nil &&
		r.WalkStack == nil &&
		r.WeaponType == nil &&
		r.Weight == nil &&
		r.Worth == nil {
		return fmt.Errorf("at least one field must be sent to update")
	}

	return nil
}
