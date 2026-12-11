package session

import (
	"github.com/FlanChanXwO/javdb-cli/internal/config/paths"
	"github.com/FlanChanXwO/javdb-cli/internal/config/settings"
	"github.com/FlanChanXwO/javdb-cli/internal/models"
)

// ModelResources 只解析本机模型设置与下载代理，避免触发 JavDB 选线或账号读取。
func ModelResources(options *Options) (*models.Manager, settings.Settings, error) {
	path, err := paths.ConfigPath()
	if err != nil {
		return nil, settings.Settings{}, err
	}
	config, err := settings.LoadFile(path)
	if err != nil {
		return nil, config, err
	}
	proxy, err := settings.ResolveProxy(config, options.Proxy)
	if err != nil {
		return nil, config, err
	}
	root, err := paths.Dir()
	if err != nil {
		return nil, config, err
	}
	manager, err := models.New(root, proxy)
	return manager, config, err
}
