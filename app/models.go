package app

type Person struct {
	Name    string `json:"name"`
	Surname string `json:"surname"`
	About   string `json:"about"`
}

type DebtInfo struct {
	Customer Person `json:"customer"`
	Debt     int64  `json:"debt"`
}
