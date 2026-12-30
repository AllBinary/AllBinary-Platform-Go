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

type AnalogControllerConfigurationFactory struct {
    SCALE_FACTOR int
    SCALE_VALUE int
    Available bool
    AnalogControllerConfigurationEvent *AnalogControllerConfigurationEvent
}

var AnalogControllerConfigurationFactory_Instance *AnalogControllerConfigurationFactory 

func (this *AnalogControllerConfigurationFactory) initFields() {
    this.SCALE_FACTOR = ScaleFactorFactory_GetInstance().DEFAULT_SCALE_FACTOR
    this.SCALE_VALUE = ScaleFactorFactory_GetInstance().DEFAULT_SCALE_VALUE
    
    this.AnalogControllerConfigurationEvent = NewAnalogControllerConfigurationEvent(this)
}


func AnalogControllerConfigurationFactory_GetInstance() *AnalogControllerConfigurationFactory {
AnalogControllerConfigurationFactory_EnsureInitialized()

        return (*AnalogControllerConfigurationFactory_Instance_Access())
}


func NewAnalogControllerConfigurationFactory() *AnalogControllerConfigurationFactory {
javaObject := new(AnalogControllerConfigurationFactory)
 return JavaInit_NewAnalogControllerConfigurationFactory(javaObject, javaObject) }
func JavaInit_NewAnalogControllerConfigurationFactory(this *AnalogControllerConfigurationFactory, javaSelf any) *AnalogControllerConfigurationFactory {
AnalogControllerConfigurationFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *AnalogControllerConfigurationFactory) IsAvailable() bool {
        return this.Available
}


// throws Exception
func (this *AnalogControllerConfigurationFactory) SetAvailable(available bool) {
        this.Available = available
        AnalogControllerConfigurationEventHandler_GetInstance().FireEvent(this.AnalogControllerConfigurationEvent)
}


var AnalogControllerConfigurationFactory_classInit JavaClassInit
func AnalogControllerConfigurationFactory_EnsureInitialized() {
AnalogControllerConfigurationFactory_classInit.Ensure(func() {
AnalogControllerConfigurationFactory_Instance = NewAnalogControllerConfigurationFactory()
})
}
func AnalogControllerConfigurationFactory_Instance_Access() **AnalogControllerConfigurationFactory { AnalogControllerConfigurationFactory_EnsureInitialized(); return &AnalogControllerConfigurationFactory_Instance }
