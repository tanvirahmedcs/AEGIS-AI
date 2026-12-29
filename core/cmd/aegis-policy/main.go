package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/tanvirahmedcs/AEGIS-AI/core/policy"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: aegis-policy <validate|check> [options]")
	}
	command := args[0]
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	file := flags.String("authorization", "", "path to an authorization JSON file")
	target := flags.String("target", "", "absolute HTTP(S) target URL to check")
	atText := flags.String("at", "", "RFC3339 time for the policy check (defaults to current UTC time)")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 || *file == "" {
		return errors.New("provide --authorization and no positional arguments")
	}

	authorization, err := readAuthorization(*file)
	if err != nil {
		return err
	}
	if err := authorization.Validate(); err != nil {
		return err
	}

	switch command {
	case "validate":
		_, err := fmt.Fprintln(stdout, "authorization is structurally valid")
		return err
	case "check":
		if *target == "" {
			return errors.New("check requires --target")
		}
		at := time.Now().UTC()
		if *atText != "" {
			at, err = time.Parse(time.RFC3339, *atText)
			if err != nil {
				return fmt.Errorf("parse --at: %w", err)
			}
		}
		decision := authorization.Evaluate(*target, at)
		if err := json.NewEncoder(stdout).Encode(decision); err != nil {
			return err
		}
		if !decision.Allowed {
			return errors.New("target denied by authorization policy: " + decision.Reason)
		}
		return nil
	default:
		return fmt.Errorf("unknown command %q; expected validate or check", command)
	}
}

func readAuthorization(path string) (policy.Authorization, error) {
	file, err := os.Open(path)
	if err != nil {
		return policy.Authorization{}, fmt.Errorf("open authorization: %w", err)
	}
	defer file.Close()

	const maxAuthorizationBytes = 1 << 20
	document, err := io.ReadAll(io.LimitReader(file, maxAuthorizationBytes+1))
	if err != nil {
		return policy.Authorization{}, fmt.Errorf("read authorization: %w", err)
	}
	if len(document) > maxAuthorizationBytes {
		return policy.Authorization{}, errors.New("authorization file exceeds 1 MiB")
	}
	if err := validateUniqueJSONKeys(document); err != nil {
		return policy.Authorization{}, fmt.Errorf("decode authorization: %w", err)
	}

	var authorization policy.Authorization
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&authorization); err != nil {
		return policy.Authorization{}, fmt.Errorf("decode authorization: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return policy.Authorization{}, errors.New("decode authorization: multiple JSON values")
		}
		return policy.Authorization{}, fmt.Errorf("decode authorization trailing data: %w", err)
	}
	return authorization, nil
}

func validateUniqueJSONKeys(document []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(document))
	if err := scanJSONValue(decoder); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func scanJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := make(map[string]struct{})
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}
			key, ok := keyToken.(string)
			if !ok {
				return errors.New("object key is not a string")
			}
			if _, exists := seen[key]; exists {
				return fmt.Errorf("duplicate JSON field %q", key)
			}
			seen[key] = struct{}{}
			if err := scanJSONValue(decoder); err != nil {
				return err
			}
		}
		closing, err := decoder.Token()
		if err != nil {
			return err
		}
		if closing != json.Delim('}') {
			return errors.New("invalid JSON object")
		}
	case '[':
		for decoder.More() {
			if err := scanJSONValue(decoder); err != nil {
				return err
			}
		}
		closing, err := decoder.Token()
		if err != nil {
			return err
		}
		if closing != json.Delim(']') {
			return errors.New("invalid JSON array")
		}
	default:
		return errors.New("unexpected JSON delimiter")
	}
	return nil
}
