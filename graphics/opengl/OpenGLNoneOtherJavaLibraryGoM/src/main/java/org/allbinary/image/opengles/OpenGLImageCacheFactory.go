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

//OpenGLNoneOtherJavaLibrary
type OpenGLImageCacheFactory struct {
}

var OpenGLImageCacheFactory_IMAGE_CACHE IImageCache 

func NewOpenGLImageCacheFactory() *OpenGLImageCacheFactory {
javaObject := new(OpenGLImageCacheFactory)
 return JavaInit_NewOpenGLImageCacheFactory(javaObject, javaObject) }
func JavaInit_NewOpenGLImageCacheFactory(this *OpenGLImageCacheFactory, javaSelf any) *OpenGLImageCacheFactory {
OpenGLImageCacheFactory_EnsureInitialized()

    
    return this
}


func OpenGLImageCacheFactory_GetInstance() IImageCache {
OpenGLImageCacheFactory_EnsureInitialized()

        return (*OpenGLImageCacheFactory_IMAGE_CACHE_Access())
}


func OpenGLImageCacheFactory_Init() {
OpenGLImageCacheFactory_EnsureInitialized()

        if (*OpenGLImageCacheFactory_IMAGE_CACHE_Access()) == nil {
        }
}


var OpenGLImageCacheFactory_classInit JavaClassInit
func OpenGLImageCacheFactory_EnsureInitialized() {
OpenGLImageCacheFactory_classInit.Ensure(func() {
OpenGLImageCacheFactory_IMAGE_CACHE = (*ImageCache_NULL_IMAGE_CACHE_Access())
})
}
func OpenGLImageCacheFactory_IMAGE_CACHE_Access() *IImageCache { OpenGLImageCacheFactory_EnsureInitialized(); return &OpenGLImageCacheFactory_IMAGE_CACHE }
