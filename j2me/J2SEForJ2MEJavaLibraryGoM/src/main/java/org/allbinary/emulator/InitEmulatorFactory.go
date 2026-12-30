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

type InitEmulatorFactory struct {
    InitEmulator bool
}

var InitEmulatorFactory_Instance *InitEmulatorFactory 

func (this *InitEmulatorFactory) initFields() {
    this.InitEmulator = false
}

func NewInitEmulatorFactory() *InitEmulatorFactory {
javaObject := new(InitEmulatorFactory)
 return JavaInit_NewInitEmulatorFactory(javaObject, javaObject) }
func JavaInit_NewInitEmulatorFactory(this *InitEmulatorFactory, javaSelf any) *InitEmulatorFactory {
InitEmulatorFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func InitEmulatorFactory_GetInstance() *InitEmulatorFactory {
InitEmulatorFactory_EnsureInitialized()

        return (*InitEmulatorFactory_Instance_Access())
}


func (this *InitEmulatorFactory) SetInitEmulator(initEmulator bool) {
        this.InitEmulator = initEmulator
}


func (this *InitEmulatorFactory) IsInitEmulator() bool {
        return this.InitEmulator
}


var InitEmulatorFactory_classInit JavaClassInit
func InitEmulatorFactory_EnsureInitialized() {
InitEmulatorFactory_classInit.Ensure(func() {
InitEmulatorFactory_Instance = NewInitEmulatorFactory()
})
}
func InitEmulatorFactory_Instance_Access() **InitEmulatorFactory { InitEmulatorFactory_EnsureInitialized(); return &InitEmulatorFactory_Instance }
