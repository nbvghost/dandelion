package mapping

import (
	"fmt"
	"log"
	"reflect"
	"time"

	"github.com/nbvghost/dandelion/constrain"
	"github.com/nbvghost/dandelion/library/util"
	"github.com/pkg/errors"
)

type mapping struct {
	poolList map[string]map[string]constrain.IMapping
}

func (m *mapping) register(mapping constrain.IMapping) error {
	var ins = mapping.Instance()
	path := util.GetPkgPath(reflect.TypeOf(ins))
	if _, ok := m.poolList[path]; !ok {
		m.poolList[path] = make(map[string]constrain.IMapping)
	}

	if _, ok := m.poolList[path][mapping.Name()]; ok {
		return errors.Errorf("已经注册的instance(%s)", path)
	}
	m.poolList[path][mapping.Name()] = mapping
	return nil
}

func (m *mapping) Mapping(context constrain.IContext, handler interface{}) error {
	t := reflect.TypeOf(handler)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	v := reflect.ValueOf(handler)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	numField := t.NumField()
	for i := range numField {
		fieldT := t.Field(i)
		if tag, ok := fieldT.Tag.Lookup("mapping"); ok {
			fieldV := v.Field(i)
			name := util.GetPkgPath(fieldV.Type())
			if mp, has := m.poolList[name][tag]; has {
				cacheKey := fmt.Sprintf("mapping:%s:%s.%s", context.Token(), name, tag)
				instance, exist := context.Cache().Get(cacheKey) //.Load(cacheKey)
				if !exist {
					instance = mp.Call(context)
					if instance == nil {
						//return errors.New("mapping的Call不能返回空的实例")
						//log.Printf("%#v的Call返回空的数据", mp)
						instance = mp.Instance()
					} else {
						//context.SyncCache().Store(cacheKey, instance)
						context.Cache().Set(cacheKey, instance, 30*time.Second)
					}
				}

				mappingValue := reflect.ValueOf(instance)
				if fieldV.Kind() == reflect.Pointer {
					if mappingValue.Kind() == reflect.Pointer {
						fieldV.Set(mappingValue)
					} else {
						fieldV.Set(reflect.ValueOf(mappingValue.Interface()).Addr())
					}
				} else {
					if mappingValue.Kind() == reflect.Pointer {
						fieldV.Set(mappingValue.Elem())
					} else {
						fieldV.Set(mappingValue)
					}
				}

			} else {
				log.Println("找不到Mapping:" + name)
			}
		}
	}
	return nil
}

/*
	func (m *mapping) ViewAfter(context constrain.IContext, r constrain.IViewResult) error {
		m.Before(context, r)
		return nil
	}
*/
func (m *mapping) AddMapping(mapping constrain.IMapping) constrain.IMappingCallback {
	if err := m.register(mapping); err != nil {
		panic(err)
	}
	return m
}

func New(mappings ...constrain.IMapping) constrain.IMappingCallback {
	v := &mapping{poolList: make(map[string]map[string]constrain.IMapping)}
	for index := range mappings {
		mapping := mappings[index]
		if err := v.register(mapping); err != nil {
			panic(err)
		}
	}
	return v
}
