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

type FullScreenPaintableFactory struct {
    Paintable IPaintable
}

var FullScreenPaintableFactory_Instance *FullScreenPaintableFactory 

func (this *FullScreenPaintableFactory) initFields() {
    this.Paintable = NullPaintable_GetInstance()
}

func NewFullScreenPaintableFactory() *FullScreenPaintableFactory {
javaObject := new(FullScreenPaintableFactory)
 return JavaInit_NewFullScreenPaintableFactory(javaObject, javaObject) }
func JavaInit_NewFullScreenPaintableFactory(this *FullScreenPaintableFactory, javaSelf any) *FullScreenPaintableFactory {
FullScreenPaintableFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func FullScreenPaintableFactory_GetInstance() *FullScreenPaintableFactory {
FullScreenPaintableFactory_EnsureInitialized()

        return (*FullScreenPaintableFactory_Instance_Access())
}


var FullScreenPaintableFactory_classInit JavaClassInit
func FullScreenPaintableFactory_EnsureInitialized() {
FullScreenPaintableFactory_classInit.Ensure(func() {
FullScreenPaintableFactory_Instance = NewFullScreenPaintableFactory()
})
}
func FullScreenPaintableFactory_Instance_Access() **FullScreenPaintableFactory { FullScreenPaintableFactory_EnsureInitialized(); return &FullScreenPaintableFactory_Instance }
