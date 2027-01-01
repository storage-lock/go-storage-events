package storage_events

import (
	"context"
	"fmt"
	"github.com/golang-infrastructure/go-iterator"
	"github.com/storage-lock/go-events"
	"github.com/storage-lock/go-storage"
	"time"
)

// WithEventSafeExecutor 带事件观测和recover的Storage执行器
type WithEventSafeExecutor struct {
	storage storage.Storage
}

// NewWithEventSafeExecutor 从给定的Storage创建一个执行器，后面就拿着这个执行器操作而不直接操作Storage了
func NewWithEventSafeExecutor(storage storage.Storage) *WithEventSafeExecutor {
	return &WithEventSafeExecutor{
		storage: storage,
	}
}

func (x *WithEventSafeExecutor) GetName(e *events.Event) (name string, err error) {

	ctx := context.Background()
	getNameAction := events.NewAction(ActionStorageGetName)

	defer func() {
		if r := recover(); r != nil {
			err = x.convertRecoveryToError(r)
			e.AddAction(getNameAction.End().SetErr(err).AddPayload(PayloadName, name)).Publish(ctx)
		}
	}()

	name = x.storage.GetName()
	e.AddAction(getNameAction.End().AddPayload(PayloadName, name)).Publish(ctx)

	return name, nil
}

func (x *WithEventSafeExecutor) Init(ctx context.Context, e *events.Event) (err error) {

	initAction := events.NewAction(ActionStorageInit)

	defer func() {
		if r := recover(); r != nil {
			err = x.convertRecoveryToError(r)
			e.AddAction(initAction.End().SetErr(err)).Publish(ctx)
		}
	}()

	err = x.storage.Init(ctx)
	e.AddAction(initAction.End().SetErr(err)).Publish(ctx)

	return
}

func (x *WithEventSafeExecutor) UpdateWithVersion(ctx context.Context, e *events.Event, lockId string, exceptedVersion, newVersion storage.Version, lockInformation *storage.LockInformation) (err error) {

	// 把相关的上下文能携带的都携带者
	updateAction := events.NewAction(ActionStorageUpdateWithVersion).
		AddPayload(PayloadLockId, lockId).
		AddPayload(PayloadExceptedVersion, exceptedVersion).
		AddPayload(PayloadNewVersion, newVersion).
		AddPayload(PayloadLockInformation, lockInformation)

	defer func() {
		if r := recover(); r != nil {
			err = x.convertRecoveryToError(r)
			e.AddAction(updateAction.End().SetErr(err)).Publish(ctx)
		}
	}()

	err = x.storage.UpdateWithVersion(ctx, lockId, exceptedVersion, newVersion, lockInformation)
	e.AddAction(updateAction.End().SetErr(err)).Publish(ctx)

	return
}

func (x *WithEventSafeExecutor) CreateWithVersion(ctx context.Context, e *events.Event, lockId string, version storage.Version, lockInformation *storage.LockInformation) (err error) {

	insertAction := events.NewAction(ActionStorageCreateWithVersion).
		AddPayload(PayloadLockId, lockId).
		AddPayload(PayloadVersion, version).
		AddPayload(PayloadLockInformation, lockInformation)

	defer func() {
		if r := recover(); r != nil {
			err = x.convertRecoveryToError(r)
			e.AddAction(insertAction.End().SetErr(err)).Publish(ctx)
		}
	}()

	err = x.storage.CreateWithVersion(ctx, lockId, version, lockInformation)
	e.AddAction(insertAction.End().SetErr(err)).Publish(ctx)

	return
}

func (x *WithEventSafeExecutor) DeleteWithVersion(ctx context.Context, e *events.Event, lockId string, exceptedVersion storage.Version, lockInformation *storage.LockInformation) (err error) {

	deleteAction := events.NewAction(ActionStorageDeleteWithVersion).
		AddPayload(PayloadLockId, lockId).
		AddPayload(PayloadExceptedVersion, exceptedVersion).
		AddPayload(PayloadLockInformation, lockInformation)

	defer func() {
		if r := recover(); r != nil {
			err = x.convertRecoveryToError(r)
			e.AddAction(deleteAction.End().SetErr(err)).Publish(ctx)
		}
	}()

	err = x.storage.DeleteWithVersion(ctx, lockId, exceptedVersion, lockInformation)
	e.AddAction(deleteAction.End().SetErr(err)).Publish(ctx)
	return err
}

func (x *WithEventSafeExecutor) Get(ctx context.Context, e *events.Event, lockId string) (lockInformationJsonString string, err error) {

	getAction := events.NewAction(ActionStorageGet).AddPayload(PayloadLockId, lockId)

	defer func() {
		if r := recover(); r != nil {
			err = x.convertRecoveryToError(r)
			// 虽然lockInformationJsonString大概率是空字符串，但是为了防止开发者二笔，这里还是将其也收集一下以免丢失数据
			e.AddAction(getAction.End().SetErr(err).AddPayload(PayloadLockInformationJsonString, lockInformationJsonString)).Publish(ctx)
		}
	}()

	lockInformationJsonString, err = x.storage.Get(ctx, lockId)
	e.AddAction(getAction.End().SetErr(err).AddPayload(PayloadLockInformationJsonString, lockInformationJsonString)).Publish(ctx)

	return
}

func (x *WithEventSafeExecutor) GetTime(ctx context.Context, e *events.Event) (time time.Time, err error) {

	getTimeAction := events.NewAction(ActionStorageGetTime)

	defer func() {
		if r := recover(); r != nil {
			err = x.convertRecoveryToError(r)
			e.AddAction(getTimeAction.End().SetErr(err).AddPayload(PayloadTime, time)).Publish(ctx)
		}
	}()

	time, err = x.storage.GetTime(ctx)
	e.AddAction(getTimeAction.End().SetErr(err).AddPayload(PayloadTime, time)).Publish(ctx)

	return
}

func (x *WithEventSafeExecutor) Close(ctx context.Context, e *events.Event) (err error) {

	closeAction := events.NewAction(ActionStorageClose)

	defer func() {
		if r := recover(); r != nil {
			err = x.convertRecoveryToError(r)
			e.AddAction(closeAction.End().SetErr(err)).Publish(ctx)
		}
	}()

	err = x.storage.Close(ctx)
	e.AddAction(closeAction.End().SetErr(err)).Publish(ctx)

	return
}

func (x *WithEventSafeExecutor) List(ctx context.Context, e *events.Event) (iterator iterator.Iterator[*storage.LockInformation], err error) {

	listAction := events.NewAction(ActionStorageList)

	defer func() {
		if r := recover(); r != nil {
			err = x.convertRecoveryToError(r)
			e.AddAction(listAction.End().SetErr(err).AddPayload(PayloadIterator, iterator)).Publish(ctx)
		}
	}()

	iterator, err = x.storage.List(ctx)
	e.AddAction(listAction.End().SetErr(err).AddPayload(PayloadIterator, iterator)).Publish(ctx)

	return
}

// 把捕捉到的异常信息转换为
func (x *WithEventSafeExecutor) convertRecoveryToError(r any) error {

	// 空值判断
	if r == nil {
		return nil
	}

	// 如果本身就是个错误的话就直接类型转换
	err, ok := r.(error)
	if ok {
		return err
	}

	return fmt.Errorf("recovered panic (%T): %s", r, panicValueString(r))
}

// panicValueString 把 panic 值渲染成可读字符串。
// panic 值不一定是 error（可能是字符串、整数或任意结构体），这里统一处理：
//   - 实现了 fmt.Stringer / error 的直接取 Error()/String()，与 %#v 相比不会把
//     结构体内部字段全打出来（日志噪音大且可能带敏感信息）；
//   - 字符串直接原样返回，避免 %#v 额外加引号；
//   - 其它类型退回 %#v 兜底，保证不丢信息。
func panicValueString(r any) (s string) {
	// 任何类型的 String() 都可能自己 panic（比如 nil 指针接收者），这里兜住，
	// 打日志的路径绝不能因为格式化再挂一次。
	defer func() {
		if recover() != nil {
			s = fmt.Sprintf("<unformattable %T>", r)
		}
	}()
	switch v := r.(type) {
	case string:
		return v
	case error:
		return v.Error()
	case fmt.Stringer:
		return v.String()
	default:
		return fmt.Sprintf("%#v", r)
	}
}
