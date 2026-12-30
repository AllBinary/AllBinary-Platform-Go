/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2003 AllBinary 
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
// GoLazyPackageConverter: moved to the ag Go package (uses ag classes)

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

type SelectedRTSLayersPlayerDowngradeGameInputProcessor struct {
    SelectedRTSLayersPlayerGameInputProcessor
}



func NewSelectedRTSLayersPlayerDowngradeGameInputProcessor(selectedRTSLayersPlayerGameInput *SelectedRTSLayersPlayerGameInput) *SelectedRTSLayersPlayerDowngradeGameInputProcessor {
javaObject := new(SelectedRTSLayersPlayerDowngradeGameInputProcessor)
 return JavaInit_NewSelectedRTSLayersPlayerDowngradeGameInputProcessor(javaObject, javaObject, selectedRTSLayersPlayerGameInput) }
func JavaInit_NewSelectedRTSLayersPlayerDowngradeGameInputProcessor(this *SelectedRTSLayersPlayerDowngradeGameInputProcessor, javaSelf any, selectedRTSLayersPlayerGameInput *SelectedRTSLayersPlayerGameInput) *SelectedRTSLayersPlayerDowngradeGameInputProcessor {
    
        JavaInit_NewSelectedRTSLayersPlayerGameInputProcessor(&this.SelectedRTSLayersPlayerGameInputProcessor, javaSelf, selectedRTSLayersPlayerGameInput)
    return this
}


// throws Exception
func (this *SelectedRTSLayersPlayerDowngradeGameInputProcessor) ProcessEvent(allbinaryLayerManager IAllBinaryLayerManager, gameKeyEvent *GameKeyEvent) {
allbinaryLayerManager = JavaDesktopDynamic(allbinaryLayerManager)

        this.SelectedRTSLayersPlayerGameInput.Downgrade()
}
