package entity

type Record struct {
	ID   int               `json:"id"`
	Data map[string]string `json:"data"`
}

type RecordVersionMeta struct {
	Version   int    `json:"version"`
	CreatedAt string `json:"created_at"`
}

func (d *Record) Copy() Record {
	values := d.Data

	newMap := map[string]string{}
	for key, value := range values {
		newMap[key] = value
	}

	return Record{
		ID:   d.ID,
		Data: newMap,
	}
}
