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

type AccelerometerSensorFactory struct {
}

var AccelerometerSensorFactory_AllBinaryAccelerometerSensor IAllBinaryOrientationSensor 

func NewAccelerometerSensorFactory() *AccelerometerSensorFactory {
javaObject := new(AccelerometerSensorFactory)
 return JavaInit_NewAccelerometerSensorFactory(javaObject, javaObject) }
func JavaInit_NewAccelerometerSensorFactory(this *AccelerometerSensorFactory, javaSelf any) *AccelerometerSensorFactory {
AccelerometerSensorFactory_EnsureInitialized()

    
    return this
}


// throws Exception
func AccelerometerSensorFactory_Init() {
AccelerometerSensorFactory_EnsureInitialized()

        var features *Features = Features_GetInstance(); _ = features
        var sensorFeatureFactory *SensorFeatureFactory = SensorFeatureFactory_GetInstance(); _ = sensorFeatureFactory
        if features.IsFeature(sensorFeatureFactory.ORIENTATION_SENSORS) {
            panic(errors.New(JavaDesktopString("No Orientation Sensors")))
        } else if features.IsFeature(sensorFeatureFactory.SIMULATED_ORIENTATION_SENSORS) {
            panic(errors.New(JavaDesktopString("No Simulation Sensors")))
        } else if features.IsFeature(sensorFeatureFactory.NO_ORIENTATION) {
            (*AccelerometerSensorFactory_AllBinaryAccelerometerSensor_Access()) = NewNoAccelerometerSensor()
        } else {
            panic(errors.New(JavaDesktopString("Not Such SensorFeature")))
        }
}


func AccelerometerSensorFactory_GetInstance() IAllBinaryOrientationSensor {
AccelerometerSensorFactory_EnsureInitialized()

        return (*AccelerometerSensorFactory_AllBinaryAccelerometerSensor_Access())
}

var AccelerometerSensorFactory_classInit JavaClassInit
func AccelerometerSensorFactory_EnsureInitialized() {
AccelerometerSensorFactory_classInit.Ensure(func() {
AccelerometerSensorFactory_AllBinaryAccelerometerSensor = (*AllBinaryOrientationSensor_NULL_ALLBINARY_ORIENTATION_SENSOR_Access())
})
}
func AccelerometerSensorFactory_AllBinaryAccelerometerSensor_Access() *IAllBinaryOrientationSensor { AccelerometerSensorFactory_EnsureInitialized(); return &AccelerometerSensorFactory_AllBinaryAccelerometerSensor }
