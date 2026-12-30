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

type TouchButtonReverseResource struct {
    TouchButtonResource
}

var TouchButtonReverseResource_Instance ITouchButtonResource 


func TouchButtonReverseResource_GetInstance() ITouchButtonResource {
TouchButtonReverseResource_EnsureInitialized()

        return (*TouchButtonReverseResource_Instance_Access())
}


func NewTouchButtonReverseResource() *TouchButtonReverseResource {
javaObject := new(TouchButtonReverseResource)
 return JavaInit_NewTouchButtonReverseResource(javaObject, javaObject) }
func JavaInit_NewTouchButtonReverseResource(this *TouchButtonReverseResource, javaSelf any) *TouchButtonReverseResource {
TouchButtonReverseResource_EnsureInitialized()

    
        JavaInit_NewTouchButtonResource(&this.TouchButtonResource, javaSelf, "/touch_button_reverse_64_by_64.png", "/touch_button_reverse_hint_64_by_64.png")
    return this
}


var TouchButtonReverseResource_classInit JavaClassInit
func TouchButtonReverseResource_EnsureInitialized() {
TouchButtonReverseResource_classInit.Ensure(func() {
TouchButtonReverseResource_Instance = NewTouchButtonReverseResource()
})
}
func TouchButtonReverseResource_Instance_Access() *ITouchButtonResource { TouchButtonReverseResource_EnsureInitialized(); return &TouchButtonReverseResource_Instance }
