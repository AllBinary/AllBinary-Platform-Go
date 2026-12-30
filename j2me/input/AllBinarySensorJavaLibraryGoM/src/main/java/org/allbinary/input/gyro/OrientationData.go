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

type OrientationData struct {
    ORIENTATION_SENSOR_INPUT string
    ORIENTATION_TYPE string
}

var OrientationData_SINGLETON *OrientationData 

func (this *OrientationData) initFields() {
    this.ORIENTATION_SENSOR_INPUT = "Orientation Sensor Input"
    this.ORIENTATION_TYPE = "Orientation Type"
}


func NewOrientationData() *OrientationData {
javaObject := new(OrientationData)
 return JavaInit_NewOrientationData(javaObject, javaObject) }
func JavaInit_NewOrientationData(this *OrientationData, javaSelf any) *OrientationData {
OrientationData_EnsureInitialized()

    
    this.initFields()
    return this
}


func OrientationData_GetInstance() *OrientationData {
OrientationData_EnsureInitialized()

        return (*OrientationData_SINGLETON_Access())
}


var OrientationData_classInit JavaClassInit
func OrientationData_EnsureInitialized() {
OrientationData_classInit.Ensure(func() {
OrientationData_SINGLETON = NewOrientationData()
})
}
func OrientationData_SINGLETON_Access() **OrientationData { OrientationData_EnsureInitialized(); return &OrientationData_SINGLETON }
