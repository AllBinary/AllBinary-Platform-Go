/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type PlatformBitmapBaseFactory struct {
javaDesktopSelf any

}

// The Java class PlatformBitmapBaseFactory has subclasses so its variables are this interface
type IPlatformBitmapBaseFactory interface {
    PlatformBitmapBaseFactory_() *PlatformBitmapBaseFactory
    CreateBitmap(image IImage) IPlatformBitmapBase
}

func (this *PlatformBitmapBaseFactory) PlatformBitmapBaseFactory_() *PlatformBitmapBaseFactory {
    return this
}

var PlatformBitmapBaseFactory_NULL_PLATFORM_BITMAP_BASE_FACTORY IPlatformBitmapBaseFactory 

func NewPlatformBitmapBaseFactory() *PlatformBitmapBaseFactory {
javaObject := new(PlatformBitmapBaseFactory)
 return JavaInit_NewPlatformBitmapBaseFactory(javaObject, javaObject) }
func JavaInit_NewPlatformBitmapBaseFactory(this *PlatformBitmapBaseFactory, javaSelf any) *PlatformBitmapBaseFactory {
this.javaDesktopSelf = javaSelf

PlatformBitmapBaseFactory_EnsureInitialized()

    
    return this
}


func (this *PlatformBitmapBaseFactory) CreateBitmap(image IImage) IPlatformBitmapBase {
image = JavaDesktopDynamic(image)

        return (*PlatformBitmapBase_NULL_PLATFORM_BITMAP_BASE_Access())
}


var PlatformBitmapBaseFactory_classInit JavaClassInit
func PlatformBitmapBaseFactory_EnsureInitialized() {
PlatformBitmapBaseFactory_classInit.Ensure(func() {
PlatformBitmapBaseFactory_NULL_PLATFORM_BITMAP_BASE_FACTORY = NewPlatformBitmapBaseFactory()
})
}
func PlatformBitmapBaseFactory_NULL_PLATFORM_BITMAP_BASE_FACTORY_Access() *IPlatformBitmapBaseFactory { PlatformBitmapBaseFactory_EnsureInitialized(); return &PlatformBitmapBaseFactory_NULL_PLATFORM_BITMAP_BASE_FACTORY }

func (this *PlatformBitmapBaseFactory) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *PlatformBitmapBaseFactory) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
