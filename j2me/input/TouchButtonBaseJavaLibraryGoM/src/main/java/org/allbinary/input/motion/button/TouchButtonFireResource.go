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

type TouchButtonFireResource struct {
    TouchButtonResource
}

var TouchButtonFireResource_Instance ITouchButtonResource 


func TouchButtonFireResource_GetInstance() ITouchButtonResource {
TouchButtonFireResource_EnsureInitialized()

        return (*TouchButtonFireResource_Instance_Access())
}


func NewTouchButtonFireResource() *TouchButtonFireResource {
javaObject := new(TouchButtonFireResource)
 return JavaInit_NewTouchButtonFireResource(javaObject, javaObject) }
func JavaInit_NewTouchButtonFireResource(this *TouchButtonFireResource, javaSelf any) *TouchButtonFireResource {
TouchButtonFireResource_EnsureInitialized()

    
        JavaInit_NewTouchButtonResource(&this.TouchButtonResource, javaSelf, "/touch_button_fire_64_by_64.png", "/touch_button_fire_hint_64_by_64.png")
    return this
}


var TouchButtonFireResource_classInit JavaClassInit
func TouchButtonFireResource_EnsureInitialized() {
TouchButtonFireResource_classInit.Ensure(func() {
TouchButtonFireResource_Instance = NewTouchButtonFireResource()
})
}
func TouchButtonFireResource_Instance_Access() *ITouchButtonResource { TouchButtonFireResource_EnsureInitialized(); return &TouchButtonFireResource_Instance }
