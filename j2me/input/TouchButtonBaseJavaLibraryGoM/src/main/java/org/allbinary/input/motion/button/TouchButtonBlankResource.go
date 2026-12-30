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

type TouchButtonBlankResource struct {
    TouchButtonResource
}

var TouchButtonBlankResource_Instance ITouchButtonResource 


func TouchButtonBlankResource_GetInstance() ITouchButtonResource {
TouchButtonBlankResource_EnsureInitialized()

        return (*TouchButtonBlankResource_Instance_Access())
}


func NewTouchButtonBlankResource() *TouchButtonBlankResource {
javaObject := new(TouchButtonBlankResource)
 return JavaInit_NewTouchButtonBlankResource(javaObject, javaObject) }
func JavaInit_NewTouchButtonBlankResource(this *TouchButtonBlankResource, javaSelf any) *TouchButtonBlankResource {
TouchButtonBlankResource_EnsureInitialized()

    
        JavaInit_NewTouchButtonResource(&this.TouchButtonResource, javaSelf, "/touch_button_64_by_64.png", "/touch_button_hint_64_by_64.png")
    return this
}


var TouchButtonBlankResource_classInit JavaClassInit
func TouchButtonBlankResource_EnsureInitialized() {
TouchButtonBlankResource_classInit.Ensure(func() {
TouchButtonBlankResource_Instance = NewTouchButtonBlankResource()
})
}
func TouchButtonBlankResource_Instance_Access() *ITouchButtonResource { TouchButtonBlankResource_EnsureInitialized(); return &TouchButtonBlankResource_Instance }
