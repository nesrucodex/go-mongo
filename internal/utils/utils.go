package utils

import (
	"encoding/json"
	"os"
	"os/signal"
	"syscall"
)

func WaitForInterrupt() <-chan os.Signal {
  sigChan := make(chan os.Signal, 1)

  signal.Notify(
    sigChan,
    os.Interrupt,
    syscall.SIGTERM,
  )

  return sigChan
}


func Map[T any, R any](items []T, fn func(T) R) []R {
  result := make([]R, len(items))

  for i, item := range items {
    result[i] = fn(item)
  }

  return result
}


// Omit dynamically removes specified fields from a struct or map.
func Omit(input any, keysToOmit ...string) (map[string]any, error) {
	// Marshal the input (struct or map) to JSON bytes
	data, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}

	// Unmarshal the JSON bytes into a dynamic map
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	// Delete the unwanted keys from the map
	for _, key := range keysToOmit {
		delete(result, key)
	}

	return result, nil
}


// OmitDeep removes fields from the input, including inside nested maps and arrays.
func OmitDeep(input any, keysToOmit ...string) (map[string]any, error) {
	data, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	// Convert the keys to a map for faster O(1) lookups during recursion
	omitMap := make(map[string]bool)
	for _, k := range keysToOmit {
		omitMap[k] = true
	}

	cleanMap(result, omitMap)

	return result, nil
}

// cleanMap recursively traverses the map and deletes matching keys
func cleanMap(m map[string]any, omitMap map[string]bool) {
	for k, v := range m {
		// If the key is in our omit list, delete it
		if omitMap[k] {
			delete(m, k)
			continue
		}

		// If the value is a nested map, traverse into it
		if nestedMap, ok := v.(map[string]any); ok {
			cleanMap(nestedMap, omitMap)
		}

		// If the value is an array/slice, check inside each item
		if slice, ok := v.([]any); ok {
			for _, item := range slice {
				if nestedMap, ok := item.(map[string]any); ok {
					cleanMap(nestedMap, omitMap)
				}
			}
		}
	}
}




