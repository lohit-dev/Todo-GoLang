package commands

import "todo/core"

func newService() (*core.Service, error) {
	store, err := core.NewCSVStore()
	if err != nil {
		return nil, err
	}

	return core.NewService(store), nil
}
