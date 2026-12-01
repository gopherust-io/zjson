package tape

import "github.com/gopherust-io/zjson/internal/scan"

// validateValue validates one JSON value starting at i (already past leading WS
// for the top-level caller's first value; nested calls skip WS themselves).
func validateValue(data []byte, i, depth, maxDepth int) (int, error) {
	if depth > maxDepth {
		return i, &Error{Offset: i, Msg: "max depth exceeded"}
	}
	if i >= len(data) {
		return i, &Error{Offset: i, Msg: "unexpected end"}
	}
	switch data[i] {
	case '{':
		return validateObject(data, i, depth, maxDepth)
	case '[':
		return validateArray(data, i, depth, maxDepth)
	case '"':
		return validateStringAt(data, i)
	case 't':
		return validateLiteral(data, i, "true")
	case 'f':
		return validateLiteral(data, i, "false")
	case 'n':
		return validateLiteral(data, i, "null")
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return validateNumberAt(data, i)
	default:
		return i, &Error{Offset: i, Msg: "invalid value"}
	}
}

func validateObject(data []byte, i, depth, maxDepth int) (int, error) {
	i++ // '{'
	i = scan.SkipWS(data, i)
	if i < len(data) && data[i] == '}' {
		return i + 1, nil
	}
	for {
		i = scan.SkipWS(data, i)
		if i >= len(data) || data[i] != '"' {
			return i, &Error{Offset: i, Msg: "expected object key"}
		}
		var err error
		i, err = validateStringAt(data, i)
		if err != nil {
			return i, err
		}
		i = scan.SkipWS(data, i)
		if i >= len(data) || data[i] != ':' {
			return i, &Error{Offset: i, Msg: "expected ':'"}
		}
		i++
		i = scan.SkipWS(data, i)
		i, err = validateValue(data, i, depth+1, maxDepth)
		if err != nil {
			return i, err
		}
		i = scan.SkipWS(data, i)
		if i >= len(data) {
			return i, &Error{Offset: i, Msg: "unclosed object"}
		}
		switch data[i] {
		case ',':
			i++
			i = scan.SkipWS(data, i)
			if i < len(data) && data[i] == '}' {
				return i, &Error{Offset: i, Msg: "trailing comma"}
			}
		case '}':
			return i + 1, nil
		default:
			return i, &Error{Offset: i, Msg: "expected ',' or '}'"}
		}
	}
}

func validateArray(data []byte, i, depth, maxDepth int) (int, error) {
	i++ // '['
	i = scan.SkipWS(data, i)
	if i < len(data) && data[i] == ']' {
		return i + 1, nil
	}
	for {
		var err error
		i, err = validateValue(data, i, depth+1, maxDepth)
		if err != nil {
			return i, err
		}
		i = scan.SkipWS(data, i)
		if i >= len(data) {
			return i, &Error{Offset: i, Msg: "unclosed array"}
		}
		switch data[i] {
		case ',':
			i++
			i = scan.SkipWS(data, i)
			if i < len(data) && data[i] == ']' {
				return i, &Error{Offset: i, Msg: "trailing comma"}
			}
		case ']':
			return i + 1, nil
		default:
			return i, &Error{Offset: i, Msg: "expected ',' or ']'"}
		}
	}
}

func validateStringAt(data []byte, i int) (int, error) {
	end, _, err := scan.ScanString(data, i)
	if err != nil {
		return i, &Error{Offset: i, Msg: err.Error()}
	}
	return end, nil
}

func validateLiteral(data []byte, i int, lit string) (int, error) {
	if i+len(lit) > len(data) {
		return i, &Error{Offset: i, Msg: "truncated literal"}
	}
	for j := 0; j < len(lit); j++ {
		if data[i+j] != lit[j] {
			return i, &Error{Offset: i, Msg: "invalid literal"}
		}
	}
	return i + len(lit), nil
}

func validateNumberAt(data []byte, i int) (int, error) {
	start := i
	if data[i] == '-' {
		i++
		if i >= len(data) || !isDigit(data[i]) {
			return start, &Error{Offset: start, Msg: "invalid number"}
		}
	}
	if i >= len(data) {
		return start, &Error{Offset: start, Msg: "invalid number"}
	}
	if data[i] == '0' {
		i++
	} else if isDigit(data[i]) {
		for i < len(data) && isDigit(data[i]) {
			i++
		}
	} else {
		return start, &Error{Offset: start, Msg: "invalid number"}
	}
	if i < len(data) && data[i] == '.' {
		i++
		if i >= len(data) || !isDigit(data[i]) {
			return start, &Error{Offset: start, Msg: "invalid number fraction"}
		}
		for i < len(data) && isDigit(data[i]) {
			i++
		}
	}
	if i < len(data) && (data[i] == 'e' || data[i] == 'E') {
		i++
		if i < len(data) && (data[i] == '+' || data[i] == '-') {
			i++
		}
		if i >= len(data) || !isDigit(data[i]) {
			return start, &Error{Offset: start, Msg: "invalid number exponent"}
		}
		for i < len(data) && isDigit(data[i]) {
			i++
		}
	}
	return i, nil
}
