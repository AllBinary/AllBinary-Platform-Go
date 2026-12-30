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

type FormPaintable struct {
    Paintable
    Form IPaintableForm
}


func (this *FormPaintable) initFields() {
    
}


func NewFormPaintable(form IPaintableForm) *FormPaintable {
form = JavaDesktopDynamic(form)

javaObject := new(FormPaintable)
 return JavaInit_NewFormPaintable(javaObject, javaObject, form) }
func JavaInit_NewFormPaintable(this *FormPaintable, javaSelf any, form IPaintableForm) *FormPaintable {
form = JavaDesktopDynamic(form)

    
    JavaInit_NewPaintable(&this.Paintable, javaSelf)
    this.initFields()
        this.Form = form
    return this
}


func (this *FormPaintable) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        this.Form.Paint(graphics)
}


func (this *FormPaintable) GetForm() IPaintableForm {
        return this.Form
}

