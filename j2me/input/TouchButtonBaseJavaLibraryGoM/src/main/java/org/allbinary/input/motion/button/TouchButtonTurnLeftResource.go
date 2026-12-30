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

type TouchButtonTurnLeftResource struct {
    TouchButtonResource
}

var TouchButtonTurnLeftResource_Instance ITouchButtonResource 


func TouchButtonTurnLeftResource_GetInstance() ITouchButtonResource {
TouchButtonTurnLeftResource_EnsureInitialized()

        return (*TouchButtonTurnLeftResource_Instance_Access())
}


func NewTouchButtonTurnLeftResource() *TouchButtonTurnLeftResource {
javaObject := new(TouchButtonTurnLeftResource)
 return JavaInit_NewTouchButtonTurnLeftResource(javaObject, javaObject) }
func JavaInit_NewTouchButtonTurnLeftResource(this *TouchButtonTurnLeftResource, javaSelf any) *TouchButtonTurnLeftResource {
TouchButtonTurnLeftResource_EnsureInitialized()

    
        JavaInit_NewTouchButtonResource(&this.TouchButtonResource, javaSelf, "/touch_button_turn_left_arrow_64_by_64.png", "/touch_button_turn_left_arrow_hint_64_by_64.png")
    return this
}


var TouchButtonTurnLeftResource_classInit JavaClassInit
func TouchButtonTurnLeftResource_EnsureInitialized() {
TouchButtonTurnLeftResource_classInit.Ensure(func() {
TouchButtonTurnLeftResource_Instance = NewTouchButtonTurnLeftResource()
})
}
func TouchButtonTurnLeftResource_Instance_Access() *ITouchButtonResource { TouchButtonTurnLeftResource_EnsureInitialized(); return &TouchButtonTurnLeftResource_Instance }
