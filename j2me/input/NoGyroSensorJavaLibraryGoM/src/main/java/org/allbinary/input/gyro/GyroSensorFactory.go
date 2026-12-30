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

type GyroSensorFactory struct {
}

var GyroSensorFactory_AllBinaryGyroSensor IAllBinaryOrientationSensor 

func NewGyroSensorFactory() *GyroSensorFactory {
javaObject := new(GyroSensorFactory)
 return JavaInit_NewGyroSensorFactory(javaObject, javaObject) }
func JavaInit_NewGyroSensorFactory(this *GyroSensorFactory, javaSelf any) *GyroSensorFactory {
GyroSensorFactory_EnsureInitialized()

    
    return this
}


// throws Exception
func GyroSensorFactory_Init() {
GyroSensorFactory_EnsureInitialized()

        (*GyroSensorFactory_AllBinaryGyroSensor_Access()) = NewNoGyroSensor()
}


func GyroSensorFactory_GetInstance() IAllBinaryOrientationSensor {
GyroSensorFactory_EnsureInitialized()

        return (*GyroSensorFactory_AllBinaryGyroSensor_Access())
}

var GyroSensorFactory_classInit JavaClassInit
func GyroSensorFactory_EnsureInitialized() {
GyroSensorFactory_classInit.Ensure(func() {
GyroSensorFactory_AllBinaryGyroSensor = (*AllBinaryOrientationSensor_NULL_ALLBINARY_ORIENTATION_SENSOR_Access())
})
}
func GyroSensorFactory_AllBinaryGyroSensor_Access() *IAllBinaryOrientationSensor { GyroSensorFactory_EnsureInitialized(); return &GyroSensorFactory_AllBinaryGyroSensor }
