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

type InputProcessorFactory struct {
    InputProcessor IInputProcessor
}

var InputProcessorFactory_Instance *InputProcessorFactory 

func (this *InputProcessorFactory) initFields() {
    this.InputProcessor = NewInputProcessor()
}

func NewInputProcessorFactory() *InputProcessorFactory {
javaObject := new(InputProcessorFactory)
 return JavaInit_NewInputProcessorFactory(javaObject, javaObject) }
func JavaInit_NewInputProcessorFactory(this *InputProcessorFactory, javaSelf any) *InputProcessorFactory {
InputProcessorFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func InputProcessorFactory_GetInstance() *InputProcessorFactory {
InputProcessorFactory_EnsureInitialized()

        return (*InputProcessorFactory_Instance_Access())
}


func (this *InputProcessorFactory) GetInputProcessor() IInputProcessor {
        return this.InputProcessor
}


var InputProcessorFactory_classInit JavaClassInit
func InputProcessorFactory_EnsureInitialized() {
InputProcessorFactory_classInit.Ensure(func() {
InputProcessorFactory_Instance = NewInputProcessorFactory()
})
}
func InputProcessorFactory_Instance_Access() **InputProcessorFactory { InputProcessorFactory_EnsureInitialized(); return &InputProcessorFactory_Instance }
