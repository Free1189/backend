package handler

import "fmt"

type CreateOpeningRequest struct {
	Role     string `json:"role"`
	Company  string `json:"company"`
	Location string `json:"location"`
	Remote   *bool  `json:"remote"`
	Link     string `json:"link"`
	Salary   int64  `json:"salary"`
}

func (r *CreateOpeningRequest) Validate() error {
	if r.Role == "" {
		return fmt.Errorf("role is required")

	}
	if r.Company == ""{
		return fmt.Errorf("Company is required")
	}

	if r.Location == "" {
		return fmt.Errorf("Location is required")
	}
	if r.Remote == nil {
		return fmt.Errorf("Remote is required") 
	}
	if r.Link == "" {
		return fmt.Errorf("Link is required")

	}
	if r.Salary == 00 {
		return fmt.Errorf("Salary is required")
	}

	return nil 

}

