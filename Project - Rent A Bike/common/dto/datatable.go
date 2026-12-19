package dto

type Datatable struct {
	Trash     int32  `json:"trash" bson:"trash"`           // 0 or 1
	Limit     int32  `json:"limit" bson:"limit"`           // 10 or other
	Page      int32  `json:"page" bson:"page"`             // 1
	Search    string `json:"search" bson:"search"`         // search fild
	Order     string `json:"order" bson:"order"`           // name_fild
	Sort      string `json:"sort" bson:"sort"`             // asc or desc
	OrderSort string `json:"order_sort" bson:"order_sort"` // name_1 asc,name_2 desc,name_3 asc
	Filter    string `json:"filter" bson:"filter"`         // {"status":["success","failed"],"jabatan_id":[1,2,3],"deleted":false}
}

// type OrderSort struct {
// 	Key  string `json:"key" bson:"key"`
// 	Sort string `json:"sort" bson:"sort"`
// }
