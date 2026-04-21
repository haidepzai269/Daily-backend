package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func ConnectRedis() error {
	redisURL := os.Getenv("REDIS_UPSTASH_TCP_URL")
	if redisURL == "" {
		redisURL = os.Getenv("REDIS_URL")
	}
	if redisURL == "" {
		redisURL = os.Getenv("REDIS_LOCAL_URL")
	}
	
	if redisURL == "" {
		return fmt.Errorf("chưa cấu hình REDIS_URL trong .env (Cần TCP URL cho Go)")
	}

	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return fmt.Errorf("unable to parse REDIS_URL: %w", err)
	}

	client := redis.NewClient(opts)

	if err := client.Ping(context.Background()).Err(); err != nil {
		return fmt.Errorf("redis ping failed: %w", err)
	}

	RedisClient = client
	fmt.Println("Connected to Redis!")
	return nil
}

func CloseRedis() {
	if RedisClient != nil {
		RedisClient.Close()
	}
}

const UserBloomKey = "bloom:users:emails"

// InitializeBloomFilter loads all active user emails into the bloom filter
func InitializeBloomFilter(ctx context.Context) error {
	if RedisClient == nil {
		return fmt.Errorf("redis not connected")
	}

	// Delete old filter to rebuild
	RedisClient.Del(ctx, UserBloomKey)

	// Fetch all emails from DB
	query := `SELECT email FROM users WHERE deleted_at IS NULL`
	rows, err := DB.Query(ctx, query)
	if err != nil {
		return err
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			continue
		}
		if err := AddToBloomFilter(ctx, UserBloomKey, email); err != nil {
			return err
		}
		count++
	}

	fmt.Printf("Bloom Filter initialized with %d emails\n", count)
	return nil
}

// SetCache lưu dữ liệu vào Redis dưới dạng JSON
func SetCache(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	if RedisClient == nil {
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return RedisClient.Set(ctx, key, data, expiration).Err()
}

// GetCache lấy dữ liệu từ Redis và giải mã JSON
func GetCache(ctx context.Context, key string, dest interface{}) error {
	if RedisClient == nil {
		return redis.Nil
	}
	data, err := RedisClient.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// DeleteCache xóa một key khỏi Redis
func DeleteCache(ctx context.Context, key string) error {
	if RedisClient == nil {
		return nil
	}
	return RedisClient.Del(ctx, key).Err()
}

// DeletePattern xóa các key theo pattern (ví dụ: "cache:user:123:*")
func DeletePattern(ctx context.Context, pattern string) error {
	if RedisClient == nil {
		return nil
	}
	iter := RedisClient.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		if err := RedisClient.Del(ctx, iter.Val()).Err(); err != nil {
			return err
		}
	}
	return iter.Err()
}

// AddToBloomFilter adds an item to a Redis-based bloom filter
func AddToBloomFilter(ctx context.Context, filterKey string, item string) error {
	if RedisClient == nil {
		return nil
	}
	
	// Use multiple hash functions to set bits
	hashes := getHashes(item)
	pipe := RedisClient.Pipeline()
	for _, h := range hashes {
		pipe.SetBit(ctx, filterKey, int64(h%1000000), 1)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// CheckBloomFilter checks if an item might be in the bloom filter
func CheckBloomFilter(ctx context.Context, filterKey string, item string) (bool, error) {
	if RedisClient == nil {
		return true, nil // Assume exists if Redis is down
	}

	hashes := getHashes(item)
	for _, h := range hashes {
		val, err := RedisClient.GetBit(ctx, filterKey, int64(h%1000000)).Result()
		if err != nil {
			return false, err
		}
		if val == 0 {
			return false, nil // Definitely not there
		}
	}
	return true, nil // Might be there
}

func getHashes(item string) []uint32 {
	h1 := fnv.New32a()
	h1.Write([]byte(item))
	v1 := h1.Sum32()

	h2 := fnv.New32()
	h2.Write([]byte(item + "salt1"))
	v2 := h2.Sum32()

	h3 := fnv.New32()
	h3.Write([]byte(item + "salt2"))
	v3 := h3.Sum32()

	return []uint32{v1, v2, v3}
}
