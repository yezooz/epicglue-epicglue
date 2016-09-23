package item_store_cache

type ItemStoreCache interface {
	AddTask(*worker_model.Task) error
	AddTasks([]*worker_model.Task) error
}
