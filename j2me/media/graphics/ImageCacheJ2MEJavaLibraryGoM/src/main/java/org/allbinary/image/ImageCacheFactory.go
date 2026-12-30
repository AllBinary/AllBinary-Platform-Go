/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
 * 
 * By agreeing to this license you and any business entity you represent are
 * legally bound to the AllBinary Open License Version 1 legal agreement.
 * 
 * You may obtain the AllBinary Open License Version 1 legal agreement from
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
 * 
 * Created By: Travis Berthelot
 *  
 */
// Generated Code Do Not Modify

package allbinary

import (
    "errors"
    "fmt"
    "math"
    "math/rand"
    "os"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "time"
    "unicode"
)

var _ = errors.New
var _ = fmt.Sprint
var _ = math.Abs
var _ = rand.Float64
var _ = os.Exit
var _ = reflect.TypeOf
var _ = runtime.GC
var _ = strconv.Itoa
var _ = strings.Contains
var _ = time.Now
var _ = unicode.IsDigit

type ImageCacheFactory struct {
}

var ImageCacheFactory_IMAGE_CACHE IImageCache 

func NewImageCacheFactory() *ImageCacheFactory {
javaObject := new(ImageCacheFactory)
 return JavaInit_NewImageCacheFactory(javaObject, javaObject) }
func JavaInit_NewImageCacheFactory(this *ImageCacheFactory, javaSelf any) *ImageCacheFactory {
ImageCacheFactory_EnsureInitialized()

    
    return this
}


func ImageCacheFactory_GetInstance() IImageCache {
ImageCacheFactory_EnsureInitialized()

        return (*ImageCacheFactory_IMAGE_CACHE_Access())
}


func ImageCacheFactory_Init() {
ImageCacheFactory_EnsureInitialized()

}


var ImageCacheFactory_classInit JavaClassInit
func ImageCacheFactory_EnsureInitialized() {
ImageCacheFactory_classInit.Ensure(func() {
ImageCacheFactory_IMAGE_CACHE = NewImageCache()
})
}
func ImageCacheFactory_IMAGE_CACHE_Access() *IImageCache { ImageCacheFactory_EnsureInitialized(); return &ImageCacheFactory_IMAGE_CACHE }
