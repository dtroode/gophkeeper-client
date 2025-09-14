package workerpool

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPool(t *testing.T) {
	limit := 5
	queueSize := 10

	pool := NewPool(limit, queueSize)

	assert.NotNil(t, pool)
	assert.Equal(t, limit, pool.limit)
	assert.NotNil(t, pool.jobs)
}

func TestPool_Start(t *testing.T) {
	pool := NewPool(2, 5)

	pool.Start()

	assert.NotNil(t, pool)

	pool.Close()
}

func TestPool_Submit_Success(t *testing.T) {
	pool := NewPool(1, 5)
	pool.Start()
	defer pool.Close()

	ctx := context.Background()
	expectedValue := "test-result"

	job := pool.Submit(ctx, time.Second, func(ctx context.Context) (any, error) {
		return expectedValue, nil
	}, true)

	require.NotNil(t, job)
	require.NotNil(t, job.ResCh)

	select {
	case result := <-job.ResCh:
		require.NoError(t, result.Err)
		assert.Equal(t, expectedValue, result.Value)
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for result")
	}
}

func TestPool_Submit_Error(t *testing.T) {
	pool := NewPool(1, 5)
	pool.Start()
	defer pool.Close()

	ctx := context.Background()
	expectedError := errors.New("test error")

	job := pool.Submit(ctx, time.Second, func(ctx context.Context) (any, error) {
		return nil, expectedError
	}, true)

	require.NotNil(t, job)
	require.NotNil(t, job.ResCh)

	select {
	case result := <-job.ResCh:
		require.Error(t, result.Err)
		assert.Equal(t, expectedError, result.Err)
		assert.Nil(t, result.Value)
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for result")
	}
}

func TestPool_Submit_Timeout(t *testing.T) {
	pool := NewPool(1, 5)
	pool.Start()
	defer pool.Close()

	ctx := context.Background()

	job := pool.Submit(ctx, 50*time.Millisecond, func(ctx context.Context) (any, error) {
		time.Sleep(200 * time.Millisecond)
		return "result", nil
	}, true)

	require.NotNil(t, job)
	require.NotNil(t, job.ResCh)

	select {
	case result := <-job.ResCh:
		require.Error(t, result.Err)
		assert.Contains(t, result.Err.Error(), "context deadline exceeded")
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for result")
	}
}

func TestPool_Close(t *testing.T) {
	pool := NewPool(2, 5)
	pool.Start()

	// Should not panic
	pool.Close()
}

func TestJob_Structure(t *testing.T) {
	ctx := context.Background()
	resCh := make(chan *Result, 1)
	timeout := time.Second

	job := &Job{
		Ctx:     ctx,
		Fn:      nil,
		ResCh:   resCh,
		Timeout: timeout,
	}

	assert.Equal(t, ctx, job.Ctx)
	assert.Equal(t, resCh, job.ResCh)
	assert.Equal(t, timeout, job.Timeout)
	assert.Nil(t, job.Fn)
}

func TestResult_Structure(t *testing.T) {
	err := errors.New("test error")
	value := "test value"

	result := &Result{
		Err:   err,
		Value: value,
	}

	assert.Equal(t, err, result.Err)
	assert.Equal(t, value, result.Value)
}
