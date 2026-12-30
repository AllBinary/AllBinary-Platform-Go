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

type OpenGLImageFactory struct {
}

// The Java class OpenGLImageFactory has subclasses so its variables are this interface
type IOpenGLImageFactory interface {
    OpenGLImageFactory_() *OpenGLImageFactory
    GetInstance(image IImage, bitmapFactory IPlatformBitmapBaseFactory, textureFactory IPlatformTextureBaseFactory) IImage
}

func (this *OpenGLImageFactory) OpenGLImageFactory_() *OpenGLImageFactory {
    return this
}

var OpenGLImageFactory_NULL_OPENGL_IMAGE_FACTORY IOpenGLImageFactory 

func NewOpenGLImageFactory() *OpenGLImageFactory {
javaObject := new(OpenGLImageFactory)
 return JavaInit_NewOpenGLImageFactory(javaObject, javaObject) }
func JavaInit_NewOpenGLImageFactory(this *OpenGLImageFactory, javaSelf any) *OpenGLImageFactory {
OpenGLImageFactory_EnsureInitialized()

    
    return this
}


func (this *OpenGLImageFactory) GetInstance(image IImage, bitmapFactory IPlatformBitmapBaseFactory, textureFactory IPlatformTextureBaseFactory) IImage {
textureFactory = JavaDesktopDynamic(textureFactory)

image = JavaDesktopDynamic(image)

bitmapFactory = JavaDesktopDynamic(bitmapFactory)

        panic(errors.New(fmt.Sprint()))
}


var OpenGLImageFactory_classInit JavaClassInit
func OpenGLImageFactory_EnsureInitialized() {
OpenGLImageFactory_classInit.Ensure(func() {
OpenGLImageFactory_NULL_OPENGL_IMAGE_FACTORY = NewOpenGLImageFactory()
})
}
func OpenGLImageFactory_NULL_OPENGL_IMAGE_FACTORY_Access() *IOpenGLImageFactory { OpenGLImageFactory_EnsureInitialized(); return &OpenGLImageFactory_NULL_OPENGL_IMAGE_FACTORY }
