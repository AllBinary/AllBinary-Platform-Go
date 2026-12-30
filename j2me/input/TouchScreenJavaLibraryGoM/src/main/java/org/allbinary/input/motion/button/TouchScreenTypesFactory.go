/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type TouchScreenTypesFactory struct {
    FINGER *TouchScreenType
    NOTOUCH *TouchScreenType
    STYLUS *TouchScreenType
    UNDEFINED *TouchScreenType
}

var TouchScreenTypesFactory_Instance *TouchScreenTypesFactory 

func (this *TouchScreenTypesFactory) initFields() {
    this.FINGER = NewTouchScreenType("Finger")
    this.NOTOUCH = NewTouchScreenType("No Touch")
    this.STYLUS = NewTouchScreenType("Stylus")
    this.UNDEFINED = NewTouchScreenType("Undefined")
}

func NewTouchScreenTypesFactory() *TouchScreenTypesFactory {
javaObject := new(TouchScreenTypesFactory)
 return JavaInit_NewTouchScreenTypesFactory(javaObject, javaObject) }
func JavaInit_NewTouchScreenTypesFactory(this *TouchScreenTypesFactory, javaSelf any) *TouchScreenTypesFactory {
TouchScreenTypesFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func TouchScreenTypesFactory_GetInstance() *TouchScreenTypesFactory {
TouchScreenTypesFactory_EnsureInitialized()

        return (*TouchScreenTypesFactory_Instance_Access())
}


var TouchScreenTypesFactory_classInit JavaClassInit
func TouchScreenTypesFactory_EnsureInitialized() {
TouchScreenTypesFactory_classInit.Ensure(func() {
TouchScreenTypesFactory_Instance = NewTouchScreenTypesFactory()
})
}
func TouchScreenTypesFactory_Instance_Access() **TouchScreenTypesFactory { TouchScreenTypesFactory_EnsureInitialized(); return &TouchScreenTypesFactory_Instance }
