package model

import (
	"encoding/xml"

	"gorm.io/gorm"
)

type Item struct {
	gorm.Model
	SprId         int     `json:"sprId"`
	Name          *string `json:"name,omitempty" xmlattr:"name,omitempty"`
	Description   *string `json:"description,omitempty" xmlattr:"attribute,description,omitempty"`
	Article       *string `json:"article,omitempty" xmlattr:"article,omitempty"`
	Plural        *string `json:"plural,omitempty" xmlattr:"plural,omitempty"`
	ContainerSize *string `json:"containerSize,omitempty" xmlattr:"attribute,containerSize,omitempty"`
	DecayTo       *string `json:"decayTo,omitempty" xmlattr:"attribute,decayTo,omitempty"`
	Duration      *string `json:"duration,omitempty" xmlattr:"attribute,duration,omitempty"`
	Floorchange   *string `json:"floorchange,omitempty" xmlattr:"attribute,floorchange,omitempty"`
	RotateTo      *string `json:"rotateTo,omitempty" xmlattr:"attribute,rotateTo,omitempty"`
	SlotType      *string `json:"slotType,omitempty" xmlattr:"attribute,slotType,omitempty"`
	Type          *string `json:"type,omitempty" xmlattr:"attribute,type,omitempty"`
	WalkStack     *string `json:"walkStack,omitempty" xmlattr:"attribute,walkStack,omitempty"`
	WeaponType    *string `json:"weaponType,omitempty" xmlattr:"attribute,weaponType,omitempty"`
	Weight        *string `json:"weight,omitempty" xmlattr:"attribute,weight,omitempty"`
	Worth         *string `json:"worth,omitempty" xmlattr:"attribute,worth,omitempty"`
}

type AttributeXML struct {
	Key   string `xml:"key,attr"`
	Value string `xml:"value,attr"`
}

type ItemXML struct {
	ID         uint           `xml:"id,attr"`
	Article    *string        `xml:"article,attr,omitempty"`
	Name       *string        `xml:"name,attr,omitempty"`
	Plural     *string        `xml:"plural,attr,omitempty"`
	Attributes []AttributeXML `xml:"attribute,omitempty"`
}

type ItemsXML struct {
	XMLName xml.Name  `xml:"items"`
	List    []ItemXML `xml:"item"`
}
