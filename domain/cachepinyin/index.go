package cachepinyin

import "github.com/nbvghost/dandelion/entity/model"

var PinyinCache = struct {
	ChinesePinyinCache *ChinesePinyinCache
	LanguageCache      LanguageCache
	LanguageCodeCache  LanguageCodeCache
	RedisCache         RedisCache
}{
	ChinesePinyinCache: &ChinesePinyinCache{Pinyin: make(map[string]string)},
	LanguageCache:      LanguageCache{ShowLanguage: make([]model.Language, 0)},
	LanguageCodeCache:  LanguageCodeCache{LangCode: make(map[string]string)},
}
