package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

type LinkSet struct {
	Links    map[string]string `json:"links"`
	LinksNum int               `json:"links_num"`
}

type Storage struct {
	mu       sync.RWMutex
	Data     map[int]LinkSet `json:"data"`
	NextID   int             `json:"next_id"`
	filePath string
}

func New(filePath string) (*Storage, error) {
	storage := &Storage{
		Data:     make(map[int]LinkSet),
		NextID:   1,
		filePath: filePath,
	}

	if err := storage.load(); err != nil {
		return nil, fmt.Errorf("failed to initialize storage: %v", err)
	}

	return storage, nil
}

func (s *Storage) AddLinkSet(links map[string]string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	linkSet := LinkSet{
		Links:    links,
		LinksNum: s.NextID,
	}

	s.Data[s.NextID] = linkSet
	id := s.NextID
	s.NextID++

	go func() {
		if err := s.save(); err != nil {
			fmt.Printf("Failed to save storage: %v\n", err)
		}
	}()

	return id, nil
}

func (s *Storage) GetLinkSets(linksNums []int) ([]LinkSet, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []LinkSet
	for _, num := range linksNums {
		if linkSet, exists := s.Data[num]; exists {
			result = append(result, linkSet)
		}
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("no data found for provided links_nums")
	}

	return result, nil
}

func (s *Storage) save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	file, err := os.Create(s.filePath)
	if err != nil {
		return fmt.Errorf("create file: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(s); err != nil {
		return fmt.Errorf("encode JSON: %v", err)
	}

	return nil
}

func (s *Storage) load() error {
	file, err := os.Open(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("open file: %v", err)
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(s); err != nil {
		return fmt.Errorf("decode JSON: %v", err)
	}

	return nil
}
