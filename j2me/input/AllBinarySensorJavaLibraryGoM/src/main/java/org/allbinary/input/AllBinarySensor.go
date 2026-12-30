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

type AllBinarySensor struct {
javaDesktopSelf any

    LogUtil *LogUtil
    CommonStrings *CommonStrings
}

// Implements AllBinarySensorListener

// The Java class AllBinarySensor has subclasses so its variables are this interface
type IAllBinarySensor interface {
    AllBinarySensor_() *AllBinarySensor
    Init()
    Update()
    GetId() int
    Shutdown()
    OnSensorChange()
}

func (this *AllBinarySensor) AllBinarySensor_() *AllBinarySensor {
    return this
}

var AllBinarySensor_NULL_ALLBINARY_SENSOR IAllBinarySensor 
var AllBinarySensor_Max int = 100

func (this *AllBinarySensor) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.CommonStrings = CommonStrings_GetInstance()
}


func NewAllBinarySensor() *AllBinarySensor {
javaObject := new(AllBinarySensor)
 return JavaInit_NewAllBinarySensor(javaObject, javaObject) }
func JavaInit_NewAllBinarySensor(this *AllBinarySensor, javaSelf any) *AllBinarySensor {
this.javaDesktopSelf = javaSelf

AllBinarySensor_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *AllBinarySensor) Init() {
}


// throws Exception
func (this *AllBinarySensor) Update() {
}


func AllBinarySensor_SetMax(max_ int) {
AllBinarySensor_EnsureInitialized()

        AllBinarySensor_Max = max_
}


func AllBinarySensor_GetMax() int {
AllBinarySensor_EnsureInitialized()

        return AllBinarySensor_Max
}


func (this *AllBinarySensor) GetId() int {
        return AllBinarySensor_GetMax()
}


func (this *AllBinarySensor) Shutdown() {
        this.LogUtil.PutF(this.CommonStrings.START, this, "shutdown")
}


func (this *AllBinarySensor) OnSensorChange() {
        ForcedLogUtil_Log(this.CommonStrings.NOT_IMPLEMENTED, this)
}


var AllBinarySensor_classInit JavaClassInit
func AllBinarySensor_EnsureInitialized() {
AllBinarySensor_classInit.Ensure(func() {
AllBinarySensor_NULL_ALLBINARY_SENSOR = NewAllBinarySensor()
})
}
func AllBinarySensor_NULL_ALLBINARY_SENSOR_Access() *IAllBinarySensor { AllBinarySensor_EnsureInitialized(); return &AllBinarySensor_NULL_ALLBINARY_SENSOR }

func (this *AllBinarySensor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *AllBinarySensor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
