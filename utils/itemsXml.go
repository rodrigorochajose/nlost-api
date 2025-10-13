package utils

import (
	"encoding/xml"
	"fmt"
	"io"
	"nlost-api/model"
	"os"
	"reflect"
	"strings"
)

func ExportItemsToXML(items []model.Item) (string, error) {
	var xmlItems model.ItemsXML

	for _, it := range items {
		itemXML := model.ItemXML{
			ID: uint(it.SprId),
		}

		v := reflect.ValueOf(it)
		t := reflect.TypeOf(it)

		for i := 0; i < v.NumField(); i++ {
			field := t.Field(i)
			value := v.Field(i)

			if field.Name == "Model" || field.Name == "ID" {
				continue
			}

			tag := field.Tag.Get("xmlattr")
			if tag == "" {
				continue
			}

			if value.Kind() == reflect.Ptr && !value.IsNil() {
				elem := value.Elem()

				valStr := fmt.Sprintf("%v", elem.Interface())
				parts := strings.Split(tag, ",")

				switch parts[0] {
				case "name":
					itemXML.Name = &valStr
				case "article":
					itemXML.Article = &valStr
				case "plural":
					itemXML.Plural = &valStr
				case "attribute":
					key := parts[1]
					itemXML.Attributes = append(itemXML.Attributes, model.AttributeXML{
						Key:   key,
						Value: valStr,
					})
				}
			}
		}

		xmlItems.List = append(xmlItems.List, itemXML)
	}

	xmlData, err := xml.MarshalIndent(xmlItems, "", "  ")
	if err != nil {
		return "", err
	}

	return xml.Header + string(xmlData), nil
}

func ImportItemsFromXML(filePath string) ([]model.Item, error) {
	xmlFile, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer xmlFile.Close()

	byteValue, _ := io.ReadAll(xmlFile)

	var itemsXML model.ItemsXML
	if err := xml.Unmarshal(byteValue, &itemsXML); err != nil {
		return nil, err
	}

	var items []model.Item

	for _, xItem := range itemsXML.List {
		var it model.Item

		it.SprId = int(xItem.ID)

		it.Name = xItem.Name
		it.Article = xItem.Article
		it.Plural = xItem.Plural

		v := reflect.ValueOf(&it).Elem()
		t := v.Type()

		for _, attr := range xItem.Attributes {
			for i := 0; i < t.NumField(); i++ {
				field := t.Field(i)
				tag := field.Tag.Get("xmlattr")
				if tag == "" {
					continue
				}
				parts := splitTag(tag)

				if parts[0] == "attribute" && parts[1] == attr.Key {
					f := v.Field(i)
					if f.Kind() == reflect.Ptr {
						val := attr.Value
						f.Set(reflect.ValueOf(&val))
					}
				}
			}
		}

		items = append(items, it)
	}

	return items, nil
}

func splitTag(tag string) []string {
	parts := strings.Split(tag, ",")
	return parts
}
