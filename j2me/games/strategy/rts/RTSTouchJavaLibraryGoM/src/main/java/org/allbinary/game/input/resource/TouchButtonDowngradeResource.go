/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2007 AllBinary 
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

type TouchButtonDowngradeResource struct {
    TouchButtonResource
}

var TouchButtonDowngradeResource_Instance ITouchButtonResource 


func TouchButtonDowngradeResource_GetInstance() ITouchButtonResource {
TouchButtonDowngradeResource_EnsureInitialized()

        return (*TouchButtonDowngradeResource_Instance_Access())
}


func NewTouchButtonDowngradeResource() *TouchButtonDowngradeResource {
javaObject := new(TouchButtonDowngradeResource)
 return JavaInit_NewTouchButtonDowngradeResource(javaObject, javaObject) }
func JavaInit_NewTouchButtonDowngradeResource(this *TouchButtonDowngradeResource, javaSelf any) *TouchButtonDowngradeResource {
TouchButtonDowngradeResource_EnsureInitialized()

    
        JavaInit_NewTouchButtonResource(&this.TouchButtonResource, javaSelf, "/touch_button_downgrade_64_by_64.png", "/touch_button_downgrade_hint_64_by_64.png")
    return this
}

var TouchButtonDowngradeResource_classInit JavaClassInit
func TouchButtonDowngradeResource_EnsureInitialized() {
TouchButtonDowngradeResource_classInit.Ensure(func() {
TouchButtonDowngradeResource_Instance = NewTouchButtonDowngradeResource()
})
}
func TouchButtonDowngradeResource_Instance_Access() *ITouchButtonResource { TouchButtonDowngradeResource_EnsureInitialized(); return &TouchButtonDowngradeResource_Instance }
