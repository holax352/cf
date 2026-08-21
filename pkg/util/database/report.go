package database

import (
	"github.com/teamssix/cf/pkg/cloud"
	"github.com/teamssix/cf/pkg/util/pubutil"
)

// SelectAllOSSCache 返回缓存中全部的对象存储数据 (Return all cached object storage data)
func SelectAllOSSCache() []pubutil.OSSCache {
	var OSSCache []pubutil.OSSCache
	CacheDb.Find(&OSSCache)
	return OSSCache
}

// SelectAllECSCache 返回缓存中全部的云主机数据 (Return all cached elastic compute instance data)
func SelectAllECSCache() []pubutil.ECSCache {
	var ECSCache []pubutil.ECSCache
	CacheDb.Find(&ECSCache)
	return ECSCache
}

// SelectAllRDSCache 返回缓存中全部的数据库数据 (Return all cached database instance data)
func SelectAllRDSCache() []pubutil.RDSCache {
	var RDSCache []pubutil.RDSCache
	CacheDb.Find(&RDSCache)
	return RDSCache
}

// SelectAllTakeoverConsoleCache 返回缓存中全部的控制台接管数据 (Return all cached console takeover data)
func SelectAllTakeoverConsoleCache() []pubutil.TakeoverConsoleCache {
	var TakeoverConsoleCache []pubutil.TakeoverConsoleCache
	CacheDb.Find(&TakeoverConsoleCache)
	return TakeoverConsoleCache
}

// SelectAllConfig 返回全部已配置的访问密钥 (Return all configured access keys)
func SelectAllConfig() []cloud.Config {
	return SelectConfig()
}
