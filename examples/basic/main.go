package main

import (
	"log"
	"net/http"

	"github.com/karataydev/mockgatelib/rules"
	"github.com/karataydev/mockgatelib/server"
)

func main() {
	positiveAmount := rules.Rule{
		ID:       "positive-amount",
		Enabled:  true,
		Priority: 1,
		Match: rules.Match{
			Service:  "PaymentSvc",
			Method:   rules.POST,
			Path:     "/pay",
			PathType: rules.Exact,
			Body: &rules.BodyJSONMatch{
				Conditions: []rules.Condition{
					{Field: "amount.emre", Operator: ">", Value: 0},
				},
			},
		},
		Action: rules.Action{
			Type: rules.MOCK,
			Mock: &rules.Mock{
				Status:   200,
				Headers:  map[string]string{"Content-Type": "application/json"},
				JSONBody: map[string]any{"message": "Payment accepted"},
			},
		},
	}

	nonPositiveAmount := rules.Rule{
		ID:       "nonpositive-amount",
		Enabled:  true,
		Priority: 2,
		Match: rules.Match{
			Service:  "PaymentSvc",
			Method:   rules.POST,
			Path:     "/pay",
			PathType: rules.Exact,
			Body: &rules.BodyJSONMatch{
				Conditions: []rules.Condition{
					{Field: "amount.emre", Operator: "<=", Value: 0},
				},
			},
		},
		Action: rules.Action{
			Type: rules.MOCK,
			Mock: &rules.Mock{
				Status:   400,
				JSONBody: map[string]any{"error": "Invalid amount"},
			},
		},
	}

	// Example with advanced operators
	userValidation := rules.Rule{
		ID:       "user-validation",
		Enabled:  true,
		Priority: 3,
		Match: rules.Match{
			Service:  "UserSvc",
			Method:   rules.POST,
			Path:     "/register",
			PathType: rules.Exact,
			Body: &rules.BodyJSONMatch{
				Conditions: []rules.Condition{
					{Field: "email", Operator: "regex", Value: `\w+@\w+\.\w+`},
					{Field: "role", Operator: "in", Value: []any{"user", "admin"}},
					{Field: "metadata", Operator: "not_empty", Value: nil},
				},
			},
		},
		Action: rules.Action{
			Type: rules.MOCK,
			Mock: &rules.Mock{
				Status:   201,
				JSONBody: map[string]any{"message": "User created successfully"},
			},
		},
	}

	services := []server.ServiceRule{
		{Service: "PaymentSvc", Target: "http://192.168.2.10:8081"},
	}

	srv := server.New(server.Options{
		Rules:        []rules.Rule{positiveAmount, nonPositiveAmount, userValidation},
		ServiceRules: services,
		UseHTTPS:     false,
	})

	log.Println("mockgate listening on :8080")
	http.ListenAndServe(":8080", srv.Handler())
}
