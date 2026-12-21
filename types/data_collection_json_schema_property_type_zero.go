package types

import (
	"fmt"
)

type DataCollectionJsonSchemaPropertyTypeZero string

const (
	DataCollectionJsonSchemaPropertyTypeZeroBoolean DataCollectionJsonSchemaPropertyTypeZero = "boolean"
	DataCollectionJsonSchemaPropertyTypeZeroString  DataCollectionJsonSchemaPropertyTypeZero = "string"
	DataCollectionJsonSchemaPropertyTypeZeroInteger DataCollectionJsonSchemaPropertyTypeZero = "integer"
	DataCollectionJsonSchemaPropertyTypeZeroNumber  DataCollectionJsonSchemaPropertyTypeZero = "number"
)

func NewDataCollectionJsonSchemaPropertyTypeZeroFromString(s string) (DataCollectionJsonSchemaPropertyTypeZero, error) {
	switch s {
	case "boolean":
		return DataCollectionJsonSchemaPropertyTypeZeroBoolean, nil
	case "string":
		return DataCollectionJsonSchemaPropertyTypeZeroString, nil
	case "integer":
		return DataCollectionJsonSchemaPropertyTypeZeroInteger, nil
	case "number":
		return DataCollectionJsonSchemaPropertyTypeZeroNumber, nil
	}
	var t DataCollectionJsonSchemaPropertyTypeZero
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e DataCollectionJsonSchemaPropertyTypeZero) Ptr() *DataCollectionJsonSchemaPropertyTypeZero {
	return &e
}
