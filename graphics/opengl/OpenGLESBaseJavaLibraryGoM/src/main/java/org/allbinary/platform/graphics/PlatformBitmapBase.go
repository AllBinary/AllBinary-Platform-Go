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

type PlatformBitmapBase struct {
javaDesktopSelf any

    Alpha int
    BasicColor *BasicColor
}

// The Java class PlatformBitmapBase has subclasses so its variables are this interface
type IPlatformBitmapBase interface {
    PlatformBitmapBase_() *PlatformBitmapBase
    GetWidth() int
    GetHeight() int
    GetImage() IImage
}

func (this *PlatformBitmapBase) PlatformBitmapBase_() *PlatformBitmapBase {
    return this
}

var PlatformBitmapBase_NULL_PLATFORM_BITMAP_BASE IPlatformBitmapBase 

func (this *PlatformBitmapBase) initFields() {
    this.Alpha = 255
    this.BasicColor = BasicColorFactory_GetInstance().NULL_COLOR
}

func NewPlatformBitmapBase() *PlatformBitmapBase {
javaObject := new(PlatformBitmapBase)
 return JavaInit_NewPlatformBitmapBase(javaObject, javaObject) }
func JavaInit_NewPlatformBitmapBase(this *PlatformBitmapBase, javaSelf any) *PlatformBitmapBase {
this.javaDesktopSelf = javaSelf

PlatformBitmapBase_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *PlatformBitmapBase) GetWidth() int {
        return 0
}


func (this *PlatformBitmapBase) GetHeight() int {
        return 0
}


func (this *PlatformBitmapBase) GetImage() IImage {
        return (*NullImage_NULL_IMAGE_Access())
}


var PlatformBitmapBase_classInit JavaClassInit
func PlatformBitmapBase_EnsureInitialized() {
PlatformBitmapBase_classInit.Ensure(func() {
PlatformBitmapBase_NULL_PLATFORM_BITMAP_BASE = NewPlatformBitmapBase()
})
}
func PlatformBitmapBase_NULL_PLATFORM_BITMAP_BASE_Access() *IPlatformBitmapBase { PlatformBitmapBase_EnsureInitialized(); return &PlatformBitmapBase_NULL_PLATFORM_BITMAP_BASE }

func (this *PlatformBitmapBase) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *PlatformBitmapBase) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
