package option

import (
	"sync"

	"gorm.io/gorm"

	"typun/internal/model"
)

// Options 提供站点级配置的读写，带内存缓存。
// 读取走缓存（热路径零 DB 开销），写入后失效缓存并回落 DB。
// 典型的读多写少场景；后续后台设置页写入后所有请求即时生效。
type Options struct {
	db    *gorm.DB
	mu    sync.RWMutex
	cache map[string]string // name -> value；nil 表示尚未加载
}

// New 构造 Options 服务。
func New(db *gorm.DB) *Options {
	return &Options{db: db}
}

// load 全量加载进缓存（调用方需持有写锁）。
func (o *Options) load() error {
	if o.cache != nil {
		return nil
	}
	var list []model.Option
	if err := o.db.Find(&list).Error; err != nil {
		return err
	}
	o.cache = make(map[string]string, len(list))
	for _, it := range list {
		o.cache[it.Name] = it.Value
	}
	return nil
}

// Get 读取单个配置，不存在返回空串。
func (o *Options) Get(name string) string {
	o.mu.RLock()
	if o.cache != nil {
		v := o.cache[name]
		o.mu.RUnlock()
		return v
	}
	o.mu.RUnlock()

	// 缓存未命中（首次或已失效）：升级为写锁加载
	o.mu.Lock()
	defer o.mu.Unlock()
	if err := o.load(); err != nil {
		return ""
	}
	return o.cache[name]
}

// GetDefault 读取配置，不存在时返回 def。
func (o *Options) GetDefault(name, def string) string {
	if v := o.Get(name); v != "" {
		return v
	}
	return def
}

// All 返回全部配置的副本（按需，不暴露内部 map）。
func (o *Options) All() map[string]string {
	o.mu.Lock()
	defer o.mu.Unlock()
	if err := o.load(); err != nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(o.cache))
	for k, v := range o.cache {
		out[k] = v
	}
	return out
}

// ByType 返回某类型（site/theme/plugin）下的全部配置。
func (o *Options) ByType(typ string) map[string]string {
	var list []model.Option
	o.db.Where("type = ?", typ).Find(&list)
	out := make(map[string]string, len(list))
	for _, it := range list {
		out[it.Name] = it.Value
	}
	return out
}

// Set 写入或更新单个配置并失效缓存，typ 为归属类型。
func (o *Options) Set(name, value, typ string) error {
	var it model.Option
	err := o.db.Where("name = ?", name).First(&it).Error
	switch {
	case err == gorm.ErrRecordNotFound:
		if err := o.db.Create(&model.Option{Name: name, Value: value, Type: typ}).Error; err != nil {
			return err
		}
	case err != nil:
		return err
	default:
		if err := o.db.Model(&it).Updates(map[string]any{"value": value, "type": typ}).Error; err != nil {
			return err
		}
	}
	o.invalidate()
	return nil
}

// SetMany 批量写入（单事务），用于后台"保存设置"。
func (o *Options) SetMany(kv map[string]string, typ string) error {
	err := o.db.Transaction(func(tx *gorm.DB) error {
		for name, value := range kv {
			var it model.Option
			e := tx.Where("name = ?", name).First(&it).Error
			switch {
			case e == gorm.ErrRecordNotFound:
				if err := tx.Create(&model.Option{Name: name, Value: value, Type: typ}).Error; err != nil {
					return err
				}
			case e != nil:
				return e
			default:
				if err := tx.Model(&it).Updates(map[string]any{"value": value, "type": typ}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err == nil {
		o.invalidate()
	}
	return err
}

// SeedDefaults 为缺失的默认项写入初始值（已存在的不覆盖，避免覆盖用户改过的配置）。
func (o *Options) SeedDefaults(defaults map[string]string, typ string) error {
	var existing []model.Option
	o.db.Where("name IN ?", keysOf(defaults)).Find(&existing)
	have := make(map[string]bool, len(existing))
	for _, it := range existing {
		have[it.Name] = true
	}
	err := o.db.Transaction(func(tx *gorm.DB) error {
		for name, value := range defaults {
			if have[name] {
				continue
			}
			if err := tx.Create(&model.Option{Name: name, Value: value, Type: typ}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		o.invalidate()
	}
	return err
}

func (o *Options) invalidate() {
	o.mu.Lock()
	o.cache = nil
	o.mu.Unlock()
}

func keysOf(m map[string]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}
