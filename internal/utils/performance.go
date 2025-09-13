package utils

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"time"
)

// PerformanceConfig holds performance optimization settings
type PerformanceConfig struct {
	// Memory management
	GCPercent          int           // GOGC percentage (default: 100)
	MaxMemoryMB        int           // Maximum memory usage in MB (0 = unlimited)
	GCInterval         time.Duration // Force GC interval (0 = disabled)
	
	// Connection pooling
	MaxConnections     int           // Maximum concurrent connections
	ConnectionTimeout  time.Duration // Connection timeout
	KeepAliveInterval  time.Duration // Keep-alive interval
	
	// UI optimization
	RenderThrottleMS   int           // Minimum milliseconds between renders
	MaxHistoryEntries  int           // Maximum history entries to keep
}

// DefaultPerformanceConfig returns optimized default settings
func DefaultPerformanceConfig() *PerformanceConfig {
	return &PerformanceConfig{
		GCPercent:          50,  // More aggressive GC for CLI tool
		MaxMemoryMB:        100, // Reasonable limit for CLI tool
		GCInterval:         30 * time.Second,
		MaxConnections:     10,
		ConnectionTimeout:  30 * time.Second,
		KeepAliveInterval:  60 * time.Second,
		RenderThrottleMS:   16, // ~60 FPS
		MaxHistoryEntries:  1000,
	}
}

// ApplyPerformanceOptimizations applies performance settings
func ApplyPerformanceOptimizations(config *PerformanceConfig) {
	if config == nil {
		config = DefaultPerformanceConfig()
	}
	
	// Set garbage collection percentage
	if config.GCPercent > 0 {
		debug.SetGCPercent(config.GCPercent)
	}
	
	// Set memory limit if specified
	if config.MaxMemoryMB > 0 {
		debug.SetMemoryLimit(int64(config.MaxMemoryMB) * 1024 * 1024)
	}
	
	// Start periodic GC if enabled
	if config.GCInterval > 0 {
		go func() {
			ticker := time.NewTicker(config.GCInterval)
			defer ticker.Stop()
			
			for range ticker.C {
				runtime.GC()
				debug.FreeOSMemory()
			}
		}()
	}
}

// GetMemoryStats returns current memory usage statistics
func GetMemoryStats() *runtime.MemStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return &m
}

// FormatMemorySize formats memory size in human-readable format
func FormatMemorySize(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	
	units := []string{"KB", "MB", "GB", "TB"}
	return fmt.Sprintf("%.1f %s", float64(bytes)/float64(div), units[exp])
}

// OptimizeForCLI applies CLI-specific optimizations
func OptimizeForCLI() {
	config := DefaultPerformanceConfig()
	
	// CLI tools should be more aggressive with memory management
	config.GCPercent = 50
	config.MaxMemoryMB = 50
	config.GCInterval = 15 * time.Second
	
	ApplyPerformanceOptimizations(config)
}

// ConnectionPool manages SSH connection pooling for performance
type ConnectionPool struct {
	maxConnections int
	timeout        time.Duration
	connections    map[string]*pooledConnection
}

type pooledConnection struct {
	conn      interface{}
	lastUsed  time.Time
	inUse     bool
}

// NewConnectionPool creates a new connection pool
func NewConnectionPool(maxConnections int, timeout time.Duration) *ConnectionPool {
	return &ConnectionPool{
		maxConnections: maxConnections,
		timeout:        timeout,
		connections:    make(map[string]*pooledConnection),
	}
}

// Get retrieves a connection from the pool
func (p *ConnectionPool) Get(key string) interface{} {
	if conn, exists := p.connections[key]; exists {
		if !conn.inUse && time.Since(conn.lastUsed) < p.timeout {
			conn.inUse = true
			conn.lastUsed = time.Now()
			return conn.conn
		}
	}
	return nil
}

// Put adds a connection to the pool
func (p *ConnectionPool) Put(key string, conn interface{}) {
	if len(p.connections) >= p.maxConnections {
		// Remove oldest connection
		var oldestKey string
		var oldestTime time.Time
		
		for k, v := range p.connections {
			if !v.inUse && (oldestKey == "" || v.lastUsed.Before(oldestTime)) {
				oldestKey = k
				oldestTime = v.lastUsed
			}
		}
		
		if oldestKey != "" {
			delete(p.connections, oldestKey)
		}
	}
	
	p.connections[key] = &pooledConnection{
		conn:     conn,
		lastUsed: time.Now(),
		inUse:    false,
	}
}

// Release marks a connection as not in use
func (p *ConnectionPool) Release(key string) {
	if conn, exists := p.connections[key]; exists {
		conn.inUse = false
		conn.lastUsed = time.Now()
	}
}

// Cleanup removes expired connections
func (p *ConnectionPool) Cleanup() {
	now := time.Now()
	for key, conn := range p.connections {
		if !conn.inUse && now.Sub(conn.lastUsed) > p.timeout {
			delete(p.connections, key)
		}
	}
}