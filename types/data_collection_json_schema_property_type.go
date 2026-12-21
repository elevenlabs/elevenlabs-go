package types

import (
	"encoding/json"
	"fmt"
)

type DataCollectionJsonSchemaPropertyType struct {
	DataCollectionJsonSchemaPropertyTypeZero DataCollectionJsonSchemaPropertyTypeZero
	StringList                               []string
	typ                                      string
}

func (d *DataCollectionJsonSchemaPropertyType) GetDataCollectionJsonSchemaPropertyTypeZero() DataCollectionJsonSchemaPropertyTypeZero {
	if d == nil {
		return ""
	}
	return d.DataCollectionJsonSchemaPropertyTypeZero
}

func (d *DataCollectionJsonSchemaPropertyType) GetStringList() []string {
	if d == nil {
		return nil
	}
	return d.StringList
}

func (d *DataCollectionJsonSchemaPropertyType) UnmarshalJSON(data []byte) error {
	var valueDataCollectionJsonSchemaPropertyTypeZero DataCollectionJsonSchemaPropertyTypeZero
	if err := json.Unmarshal(data, &valueDataCollectionJsonSchemaPropertyTypeZero); err == nil {
		d.typ = "DataCollectionJsonSchemaPropertyTypeZero"
		d.DataCollectionJsonSchemaPropertyTypeZero = valueDataCollectionJsonSchemaPropertyTypeZero
		return nil
	}
	var valueStringList []string
	if err := json.Unmarshal(data, &valueStringList); err == nil {
		d.typ = "StringList"
		d.StringList = valueStringList
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, d)
}

func (d DataCollectionJsonSchemaPropertyType) MarshalJSON() ([]byte, error) {
	if d.typ == "DataCollectionJsonSchemaPropertyTypeZero" || d.DataCollectionJsonSchemaPropertyTypeZero != "" {
		return json.Marshal(d.DataCollectionJsonSchemaPropertyTypeZero)
	}
	if d.typ == "StringList" || d.StringList != nil {
		return json.Marshal(d.StringList)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", d)
}

type DataCollectionJsonSchemaPropertyTypeVisitor interface {
	VisitDataCollectionJsonSchemaPropertyTypeZero(DataCollectionJsonSchemaPropertyTypeZero) error
	VisitStringList([]string) error
}

func (d *DataCollectionJsonSchemaPropertyType) Accept(visitor DataCollectionJsonSchemaPropertyTypeVisitor) error {
	if d.typ == "DataCollectionJsonSchemaPropertyTypeZero" || d.DataCollectionJsonSchemaPropertyTypeZero != "" {
		return visitor.VisitDataCollectionJsonSchemaPropertyTypeZero(d.DataCollectionJsonSchemaPropertyTypeZero)
	}
	if d.typ == "StringList" || d.StringList != nil {
		return visitor.VisitStringList(d.StringList)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", d)
}
