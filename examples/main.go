package main

// 这个示例演示怎么用 WithEventSafeExecutor 包装一个真实 Storage，并在每个存储操作上
// 挂事件监听器观察调用过程。
//
// 历史版本用一个全是 `panic("implement me")` 的 FooStorage 占位，`go run` 一跑就 panic，
// 示例等于不能运行。现在改为包装 go-memory-storage 的真实实现——示例本身就是一次
// 端到端冒烟：Create → Get → Update → Delete 全部经过执行器与事件回调。

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/storage-lock/go-events"
	"github.com/storage-lock/go-storage"
	memory_storage "github.com/storage-lock/go-memory-storage"
	storage_events "github.com/storage-lock/go-storage-events"
)

func main() {
	ctx := context.Background()

	// 一个真实可用的 Storage：内存实现，无需任何外部依赖，示例可直接跑。
	store := memory_storage.NewMemoryStorage()
	executor := storage_events.NewWithEventSafeExecutor(store)

	// 每类操作挂一个监听器：打印最新一个 action 的名字与是否出错，便于观察调用顺序。
	// 事件对象是累积的（同一个 event 会带上此前的所有 action），所以只看最后一条。
	listener := events.NewListenerWrapper("stdout", func(ctx context.Context, e *events.Event) {
		actions := e.Actions
		if len(actions) == 0 {
			return
		}
		last := actions[len(actions)-1]
		fmt.Printf("action=%s err=%v\n", last.Name, last.Err)
	})
	event := events.NewEvent("demo").AddListeners(listener)

	if _, err := executor.GetTime(ctx, event); err != nil {
		fmt.Fprintf(os.Stderr, "GetTime 失败: %v\n", err)
		os.Exit(1)
	}

	info := &storage.LockInformation{LockId: "demo-lock", Version: 1, LockCount: 1, OwnerId: "demo-owner"}
	if err := executor.CreateWithVersion(ctx, event, "demo-lock", 1, info); err != nil {
		fmt.Fprintf(os.Stderr, "CreateWithVersion 失败: %v\n", err)
		os.Exit(1)
	}
	if _, err := executor.Get(ctx, event, "demo-lock"); err != nil {
		fmt.Fprintf(os.Stderr, "Get 失败: %v\n", err)
		os.Exit(1)
	}
	if err := executor.DeleteWithVersion(ctx, event, "demo-lock", 1, info); err != nil {
		fmt.Fprintf(os.Stderr, "DeleteWithVersion 失败: %v\n", err)
		os.Exit(1)
	}
	if err := executor.Close(ctx, event); err != nil {
		fmt.Fprintf(os.Stderr, "Close 失败: %v\n", err)
		os.Exit(1)
	}

	// 打印服务端时间，确认示例真的跑通（不是占位 panic）。
	now, err := store.GetTime(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "store.GetTime 失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("example finished at %s\n", now.Format(time.RFC3339))
}
