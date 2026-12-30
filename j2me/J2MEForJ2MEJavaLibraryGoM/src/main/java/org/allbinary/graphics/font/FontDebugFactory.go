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

type FontDebugFactory struct {
}

var FontDebugFactory_Instance *FontDebugFactory 

func NewFontDebugFactory() *FontDebugFactory {
javaObject := new(FontDebugFactory)
 return JavaInit_NewFontDebugFactory(javaObject, javaObject) }
func JavaInit_NewFontDebugFactory(this *FontDebugFactory, javaSelf any) *FontDebugFactory {
FontDebugFactory_EnsureInitialized()

    
    return this
}


func FontDebugFactory_GetInstance() *FontDebugFactory {
FontDebugFactory_EnsureInitialized()

        return (*FontDebugFactory_Instance_Access())
}


func (this *FontDebugFactory) SetFont(font IFont, graphics IGraphics) {
font = JavaDesktopDynamic(font)

graphics = JavaDesktopDynamic(graphics)

        graphics.SetFont(font)
}


var FontDebugFactory_classInit JavaClassInit
func FontDebugFactory_EnsureInitialized() {
FontDebugFactory_classInit.Ensure(func() {
FontDebugFactory_Instance = NewFontDebugFactory()
})
}
func FontDebugFactory_Instance_Access() **FontDebugFactory { FontDebugFactory_EnsureInitialized(); return &FontDebugFactory_Instance }
