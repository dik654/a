package application

import queue_repository "fm-go-rpc/internal/queue/repository"

var (
	fetchUnfinalizedForHydration = queue_repository.FetchUnfinalizedForHydration
	markTasksWatching            = queue_repository.MarkTasksWatching
)
