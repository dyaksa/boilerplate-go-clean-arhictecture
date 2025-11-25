package null

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type NullTime struct {
	Valid bool
	Time  time.Time
}

func (nt *NullTime) MarshalBsonValue() (bson.Type, []byte, error) {
	if !nt.Valid {
		return bson.TypeNull, nil, nil
	}
	return bson.MarshalValue(nt.Time)
}

func (nt *NullTime) UnmarshalBsonValue(t bson.Type, data []byte) error {
	if t == bson.TypeNull {
		nt.Valid = false
		nt.Time = time.Time{}
		return nil
	}

	nt.Valid = true
	return bson.UnmarshalValue(t, data, &nt.Time)
}
