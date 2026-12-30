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

type TouchButtonStartResource struct {
    TouchButtonResource
}

var TouchButtonStartResource_Instance ITouchButtonResource 


func TouchButtonStartResource_GetInstance() ITouchButtonResource {
TouchButtonStartResource_EnsureInitialized()

        return (*TouchButtonStartResource_Instance_Access())
}


func NewTouchButtonStartResource() *TouchButtonStartResource {
javaObject := new(TouchButtonStartResource)
 return JavaInit_NewTouchButtonStartResource(javaObject, javaObject) }
func JavaInit_NewTouchButtonStartResource(this *TouchButtonStartResource, javaSelf any) *TouchButtonStartResource {
TouchButtonStartResource_EnsureInitialized()

    
        JavaInit_NewTouchButtonResource(&this.TouchButtonResource, javaSelf, "/touch_button_start_64_by_64.png", "/touch_button_start_hint_64_by_64.png")
    return this
}


var TouchButtonStartResource_classInit JavaClassInit
func TouchButtonStartResource_EnsureInitialized() {
TouchButtonStartResource_classInit.Ensure(func() {
TouchButtonStartResource_Instance = NewTouchButtonStartResource()
})
}
func TouchButtonStartResource_Instance_Access() *ITouchButtonResource { TouchButtonStartResource_EnsureInitialized(); return &TouchButtonStartResource_Instance }
