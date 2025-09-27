package rules

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// FindBestMatch finds the highest priority rule that matches the given HTTP request.
// Rules are evaluated based on service, method, path, query parameters, headers, and body content.
// Returns the rule with the lowest priority number among all matching rules.
//
// The matching process:
//  1. Extract service name from the first path segment
//  2. Filter rules by service and enabled status
//  3. Apply method, path, query, header, and body matching
//  4. Sort by priority (lower number = higher priority)
//  5. Return the first (highest priority) match
//
// Returns nil if no rules match the request.
// Returns an error if the request path doesn't contain a service or if body parsing fails.
//
// Example:
//   req := httptest.NewRequest("POST", "/PaymentService/pay", strings.NewReader(`{"amount": 100}`))
//   rule, err := rules.FindBestMatch(req, allRules)
//   if rule != nil {
//     // Execute the matched rule's action
//   }
func FindBestMatch(req *http.Request, rules []Rule) (*Rule, error) {
	service, path := extractServiceAndPath(req.URL.Path)
	if service == "" {
		return nil, fmt.Errorf("no service found in path")
	}

	var candidates []Rule
	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}

		if rule.Match.Service != service {
			continue
		}

		if !matchesMethod(rule.Match.Method, req.Method) {
			continue
		}

		if !matchesPath(rule.Match.Path, rule.Match.PathType, path) {
			continue
		}

		if !matchesQuery(rule.Match.Query, req.URL.Query()) {
			continue
		}

		if !matchesHeaders(rule.Match.Headers, req.Header) {
			continue
		}

		bodyMatches, err := matchesBody(rule.Match.Body, req)
		if err != nil {
			return nil, err
		}
		if !bodyMatches {
			continue
		}

		candidates = append(candidates, rule)
	}

	if len(candidates) == 0 {
		return nil, nil
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Priority < candidates[j].Priority
	})

	return &candidates[0], nil
}

func extractServiceAndPath(urlPath string) (service, path string) {
	parts := strings.Split(strings.TrimPrefix(urlPath, "/"), "/")
	if len(parts) == 0 {
		return "", ""
	}

	service = parts[0]
	if len(parts) == 1 {
		path = "/"
	} else {
		path = "/" + strings.Join(parts[1:], "/")
	}

	return service, path
}

func matchesMethod(ruleMethod Method, reqMethod string) bool {
	return ruleMethod == ANY || string(ruleMethod) == reqMethod
}

func matchesPath(rulePath string, pathType PathType, reqPath string) bool {
	switch pathType {
	case Exact:
		return rulePath == reqPath
	default:
		return rulePath == reqPath
	}
}

func matchesQuery(ruleQuery map[string]string, reqQuery map[string][]string) bool {
	for key, expectedValue := range ruleQuery {
		actualValues, exists := reqQuery[key]
		if !exists {
			return false
		}

		found := false
		for _, actualValue := range actualValues {
			if actualValue == expectedValue {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func matchesHeaders(ruleHeaders map[string]string, reqHeaders http.Header) bool {
	for key, expectedValue := range ruleHeaders {
		actualValue := reqHeaders.Get(key)
		if actualValue != expectedValue {
			return false
		}
	}
	return true
}

func matchesBody(bodyMatch *BodyJSONMatch, req *http.Request) (bool, error) {
	if bodyMatch == nil {
		return true, nil
	}

	if req.Body == nil {
		return len(bodyMatch.Fields) == 0 && len(bodyMatch.Conditions) == 0, nil
	}

	contentType := req.Header.Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		return false, nil
	}

	bodyBytes, err := io.ReadAll(req.Body)
	if err != nil {
		return false, err
	}
	req.Body = io.NopCloser(bytes.NewReader(bodyBytes))

	var jsonBody map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &jsonBody); err != nil {
		return false, nil
	}

	if !matchesFields(bodyMatch.Fields, jsonBody) {
		return false, nil
	}

	if !matchesConditions(bodyMatch.Conditions, jsonBody) {
		return false, nil
	}

	return true, nil
}

func matchesFields(fields map[string]any, jsonBody map[string]interface{}) bool {
	for field, expectedValue := range fields {
		actualValue := getNestedValue(jsonBody, field)
		if !reflect.DeepEqual(actualValue, expectedValue) {
			return false
		}
	}
	return true
}

func matchesConditions(conditions []Condition, jsonBody map[string]interface{}) bool {
	for _, condition := range conditions {
		actualValue := getNestedValue(jsonBody, condition.Field)
		if !evaluateCondition(actualValue, condition.Operator, condition.Value) {
			return false
		}
	}
	return true
}

func getNestedValue(data map[string]interface{}, path string) interface{} {
	parts := strings.Split(path, ".")
	var current interface{} = data

	for _, part := range parts {
		// Handle array indexing like "items[0]" or "users[1].name"
		if strings.Contains(part, "[") && strings.Contains(part, "]") {
			current = getArrayIndexValue(current, part)
			if current == nil {
				return nil
			}
			continue
		}

		// Handle object property access
		currentMap, ok := current.(map[string]interface{})
		if !ok {
			return nil
		}

		next, exists := currentMap[part]
		if !exists {
			return nil
		}

		current = next
	}

	return current
}

func getArrayIndexValue(data interface{}, fieldWithIndex string) interface{} {
	// Parse "fieldName[index]" format
	openBracket := strings.Index(fieldWithIndex, "[")
	closeBracket := strings.Index(fieldWithIndex, "]")

	if openBracket == -1 || closeBracket == -1 || closeBracket <= openBracket {
		return nil
	}

	fieldName := fieldWithIndex[:openBracket]
	indexStr := fieldWithIndex[openBracket+1:closeBracket]

	index, err := strconv.Atoi(indexStr)
	if err != nil {
		return nil
	}

	// Get the field from the current object
	var field interface{}
	if fieldName == "" {
		// Direct array access like "[0]"
		field = data
	} else {
		// Object field access like "items[0]"
		currentMap, ok := data.(map[string]interface{})
		if !ok {
			return nil
		}
		var exists bool
		field, exists = currentMap[fieldName]
		if !exists {
			return nil
		}
	}

	// Access array index
	switch arr := field.(type) {
	case []interface{}:
		if index < 0 || index >= len(arr) {
			return nil
		}
		return arr[index]
	case []map[string]interface{}:
		if index < 0 || index >= len(arr) {
			return nil
		}
		return arr[index]
	default:
		// Try to use reflection for other slice types
		val := reflect.ValueOf(field)
		if val.Kind() == reflect.Slice || val.Kind() == reflect.Array {
			if index < 0 || index >= val.Len() {
				return nil
			}
			return val.Index(index).Interface()
		}
		return nil
	}
}

func evaluateCondition(actual interface{}, operator string, expected interface{}) bool {
	if actual == nil {
		switch operator {
		case "null":
			return true
		case "not_null":
			return false
		case "empty":
			return true
		case "type":
			return fmt.Sprintf("%v", expected) == "null"
		default:
			return false
		}
	}

	switch operator {
	case "=", "==", "eq":
		return isEqual(actual, expected)
	case "!=", "ne":
		return !isEqual(actual, expected)
	case ">", "gt":
		return compareValues(actual, expected) > 0
	case "<", "lt":
		return compareValues(actual, expected) < 0
	case ">=", "gte":
		return compareValues(actual, expected) >= 0
	case "<=", "lte":
		return compareValues(actual, expected) <= 0
	case "contains":
		return evaluateContains(actual, expected)
	case "not_contains":
		return !evaluateContains(actual, expected)
	case "starts_with":
		return evaluateStartsWith(actual, expected)
	case "ends_with":
		return evaluateEndsWith(actual, expected)
	case "regex", "matches":
		return evaluateRegex(actual, expected)
	case "in":
		return evaluateIn(actual, expected)
	case "not_in":
		return !evaluateIn(actual, expected)
	case "size", "length":
		return evaluateSize(actual, expected)
	case "empty":
		return evaluateEmpty(actual)
	case "not_empty":
		return !evaluateEmpty(actual)
	case "null":
		return actual == nil
	case "not_null":
		return actual != nil
	case "type":
		return evaluateType(actual, expected)
	default:
		return false
	}
}

func compareValues(a, b interface{}) int {
	aFloat, aOk := toFloat64(a)
	bFloat, bOk := toFloat64(b)

	if aOk && bOk {
		if aFloat < bFloat {
			return -1
		} else if aFloat > bFloat {
			return 1
		}
		return 0
	}

	aStr := fmt.Sprintf("%v", a)
	bStr := fmt.Sprintf("%v", b)

	if aStr < bStr {
		return -1
	} else if aStr > bStr {
		return 1
	}
	return 0
}

func toFloat64(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	case int8:
		return float64(val), true
	case int16:
		return float64(val), true
	case int32:
		return float64(val), true
	case int64:
		return float64(val), true
	case uint:
		return float64(val), true
	case uint8:
		return float64(val), true
	case uint16:
		return float64(val), true
	case uint32:
		return float64(val), true
	case uint64:
		return float64(val), true
	case string:
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

func evaluateContains(actual, expected interface{}) bool {
	actualStr := fmt.Sprintf("%v", actual)
	expectedStr := fmt.Sprintf("%v", expected)

	// String contains
	if strings.Contains(actualStr, expectedStr) {
		return true
	}

	// Array/slice contains
	actualVal := reflect.ValueOf(actual)
	if actualVal.Kind() == reflect.Slice || actualVal.Kind() == reflect.Array {
		for i := 0; i < actualVal.Len(); i++ {
			if reflect.DeepEqual(actualVal.Index(i).Interface(), expected) {
				return true
			}
		}
	}

	// Map contains key
	if actualVal.Kind() == reflect.Map {
		expectedStr := fmt.Sprintf("%v", expected)
		for _, key := range actualVal.MapKeys() {
			if fmt.Sprintf("%v", key.Interface()) == expectedStr {
				return true
			}
		}
	}

	return false
}

func evaluateStartsWith(actual, expected interface{}) bool {
	actualStr := fmt.Sprintf("%v", actual)
	expectedStr := fmt.Sprintf("%v", expected)
	return strings.HasPrefix(actualStr, expectedStr)
}

func evaluateEndsWith(actual, expected interface{}) bool {
	actualStr := fmt.Sprintf("%v", actual)
	expectedStr := fmt.Sprintf("%v", expected)
	return strings.HasSuffix(actualStr, expectedStr)
}

func evaluateRegex(actual, expected interface{}) bool {
	actualStr := fmt.Sprintf("%v", actual)
	pattern := fmt.Sprintf("%v", expected)

	regex, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}

	return regex.MatchString(actualStr)
}

func evaluateIn(actual, expected interface{}) bool {
	expectedVal := reflect.ValueOf(expected)

	// Check if expected is a slice/array
	if expectedVal.Kind() == reflect.Slice || expectedVal.Kind() == reflect.Array {
		for i := 0; i < expectedVal.Len(); i++ {
			if reflect.DeepEqual(actual, expectedVal.Index(i).Interface()) {
				return true
			}
		}
	}

	// Check if expected is a map (check if actual is a key)
	if expectedVal.Kind() == reflect.Map {
		actualVal := reflect.ValueOf(actual)
		return expectedVal.MapIndex(actualVal).IsValid()
	}

	return false
}

func evaluateSize(actual, expected interface{}) bool {
	expectedSize, ok := toFloat64(expected)
	if !ok {
		return false
	}

	actualVal := reflect.ValueOf(actual)
	var size int

	switch actualVal.Kind() {
	case reflect.String:
		size = len(actualVal.String())
	case reflect.Slice, reflect.Array:
		size = actualVal.Len()
	case reflect.Map:
		size = len(actualVal.MapKeys())
	default:
		return false
	}

	return float64(size) == expectedSize
}

func evaluateEmpty(actual interface{}) bool {
	if actual == nil {
		return true
	}

	actualVal := reflect.ValueOf(actual)

	switch actualVal.Kind() {
	case reflect.String:
		return actualVal.String() == ""
	case reflect.Slice, reflect.Array:
		return actualVal.Len() == 0
	case reflect.Map:
		return len(actualVal.MapKeys()) == 0
	case reflect.Ptr, reflect.Interface:
		return actualVal.IsNil()
	default:
		return false
	}
}

func evaluateType(actual, expected interface{}) bool {
	expectedType := fmt.Sprintf("%v", expected)
	actualVal := reflect.ValueOf(actual)

	switch expectedType {
	case "string":
		return actualVal.Kind() == reflect.String
	case "number", "int", "integer":
		return isNumeric(actualVal.Kind())
	case "float":
		return actualVal.Kind() == reflect.Float32 || actualVal.Kind() == reflect.Float64
	case "bool", "boolean":
		return actualVal.Kind() == reflect.Bool
	case "array", "slice":
		return actualVal.Kind() == reflect.Slice || actualVal.Kind() == reflect.Array
	case "object", "map":
		return actualVal.Kind() == reflect.Map
	case "null":
		return actual == nil
	default:
		return actualVal.Type().String() == expectedType
	}
}

func isNumeric(kind reflect.Kind) bool {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		 reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		 reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func isEqual(actual, expected interface{}) bool {
	// First try direct deep equality
	if reflect.DeepEqual(actual, expected) {
		return true
	}

	// Handle numeric type conversions (common with JSON unmarshaling)
	actualFloat, actualOk := toFloat64(actual)
	expectedFloat, expectedOk := toFloat64(expected)

	if actualOk && expectedOk {
		return actualFloat == expectedFloat
	}

	// Handle string comparisons
	actualStr := fmt.Sprintf("%v", actual)
	expectedStr := fmt.Sprintf("%v", expected)

	// If both convert to the same string representation, consider them equal
	return actualStr == expectedStr
}