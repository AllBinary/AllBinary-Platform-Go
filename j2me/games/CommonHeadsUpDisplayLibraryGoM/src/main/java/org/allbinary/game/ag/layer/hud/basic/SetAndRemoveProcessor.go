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

package ag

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
    . "org/allbinary"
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
var _ = Java_Equals

type SetAndRemoveProcessor struct {
    Processor
    UpdateMeasurementProcessor IPlayerGameNotificationHud
}


func (this *SetAndRemoveProcessor) initFields() {
    
}


func NewSetAndRemoveProcessor(updateMeasurementProcessor IPlayerGameNotificationHud) *SetAndRemoveProcessor {
updateMeasurementProcessor = JavaDesktopDynamic(updateMeasurementProcessor)

javaObject := new(SetAndRemoveProcessor)
 return JavaInit_NewSetAndRemoveProcessor(javaObject, javaObject, updateMeasurementProcessor) }
func JavaInit_NewSetAndRemoveProcessor(this *SetAndRemoveProcessor, javaSelf any, updateMeasurementProcessor IPlayerGameNotificationHud) *SetAndRemoveProcessor {
updateMeasurementProcessor = JavaDesktopDynamic(updateMeasurementProcessor)

    
    JavaInit_NewProcessor(&this.Processor, javaSelf)
    this.initFields()
        this.UpdateMeasurementProcessor = updateMeasurementProcessor
    return this
}


// throws Exception
func (this *SetAndRemoveProcessor) Process() {
        this.UpdateMeasurementProcessor.SetAndRemoveProcess()
}
