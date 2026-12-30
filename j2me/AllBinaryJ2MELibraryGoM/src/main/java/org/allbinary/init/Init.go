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

type Init struct {
    CommonStrings *CommonStrings
}

// Implements InitInterface

// The Java class Init has subclasses so its variables are this interface
type IInit interface {
    Init_() *Init
    Init()
}

func (this *Init) Init_() *Init {
    return this
}


func (this *Init) initFields() {
    this.CommonStrings = CommonStrings_GetInstance()
}

func NewInit() *Init {
javaObject := new(Init)
 return JavaInit_NewInit(javaObject, javaObject) }
func JavaInit_NewInit(this *Init, javaSelf any) *Init {
    
    this.initFields()
    return this
}


// throws Exception
func (this *Init) Init() {
}

