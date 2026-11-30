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

type HtmlLengthInput struct {
    HtmlValueInput
    MAXLENGTH string
    SIZE string
    Length string
    Size string
}

// The Java class HtmlLengthInput has subclasses so its variables are this interface
type IHtmlLengthInput interface {
    IHtmlValueInput
    HtmlLengthInput_() *HtmlLengthInput
    SetMaxLength(length int)
    SetSize(size int)
}

func (this *HtmlLengthInput) HtmlLengthInput_() *HtmlLengthInput {
    return this
}


func (this *HtmlLengthInput) initFields() {
    this.MAXLENGTH = "MAXLENGTH"
    this.SIZE = "SIZE"
    
    
}


func NewHtmlLengthInput(before string, type_ string, name string, value string, after string) *HtmlLengthInput {
    this := &HtmlLengthInput{}
        this.HtmlValueInput = *NewHtmlValueInput(before, type_, name, value, after)
        this.initFields()
    return this
}


func (this *HtmlLengthInput) SetMaxLength(length int) {
        this.Length = fmt.Sprint(length)
        this.AddAttribute(this.MAXLENGTH, this.Length)
}


func (this *HtmlLengthInput) SetSize(size int) {
        this.Size = fmt.Sprint(size)
        this.AddAttribute(this.MAXLENGTH, this.Size)
}

