/**
* Page1用のスタブデータ
 */
package page2

type Page2Data struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
	CreateDate  string `json:"createDate"`
	UpdateDate  string `json:"updateDate"`
}

func GetStub(id string) Page2Data {
	list := Stub()
	for _, v := range list {
		if v.Id == id {
			return v
		}
	}
	return Page2Data{}
}

func Stub() []Page2Data {
	list := []Page2Data{}

	list = append(list, Page2Data{
		Id:          "1",
		Name:        "ItemName 01",
		Code:        "N0001",
		Description: "description test sample ....",
		CreateDate:  "2026/06/22 00:00",
		UpdateDate:  "2026/06/23 11:00",
	})

	list = append(list, Page2Data{
		Id:          "2",
		Name:        "ItemName 02",
		Code:        "N0002",
		Description: "description test sample ....",
		CreateDate:  "2026/06/22 00:01",
		UpdateDate:  "2026/06/23 11:01",
	})

	list = append(list, Page2Data{
		Id:          "3",
		Name:        "ItemName 03",
		Code:        "N0003",
		Description: "description test sample ....",
		CreateDate:  "2026/06/22 00:02",
		UpdateDate:  "2026/06/23 11:02",
	})

	return list
}
