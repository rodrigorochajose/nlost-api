package utils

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
