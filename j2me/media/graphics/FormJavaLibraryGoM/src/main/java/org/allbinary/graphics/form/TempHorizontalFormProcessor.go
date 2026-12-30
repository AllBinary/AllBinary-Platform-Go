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

type TempHorizontalFormProcessor struct {
    Processor
    ScrollCurrentSelectionForm IScrollCurrentSelectionForm
}


func (this *TempHorizontalFormProcessor) initFields() {
    
}


func NewTempHorizontalFormProcessor(scrollCurrentSelectionForm IScrollCurrentSelectionForm) *TempHorizontalFormProcessor {
scrollCurrentSelectionForm = JavaDesktopDynamic(scrollCurrentSelectionForm)

javaObject := new(TempHorizontalFormProcessor)
 return JavaInit_NewTempHorizontalFormProcessor(javaObject, javaObject, scrollCurrentSelectionForm) }
func JavaInit_NewTempHorizontalFormProcessor(this *TempHorizontalFormProcessor, javaSelf any, scrollCurrentSelectionForm IScrollCurrentSelectionForm) *TempHorizontalFormProcessor {
scrollCurrentSelectionForm = JavaDesktopDynamic(scrollCurrentSelectionForm)

    
    JavaInit_NewProcessor(&this.Processor, javaSelf)
    this.initFields()
        this.ScrollCurrentSelectionForm = scrollCurrentSelectionForm
    return this
}


// throws Exception
func (this *TempHorizontalFormProcessor) Process() {
        this.ScrollCurrentSelectionForm.ProcessTempHorizontalForm()
        this.ScrollCurrentSelectionForm.ScrollCurrentSelectionForm_().Processor = Processor_GetInstance()
}

