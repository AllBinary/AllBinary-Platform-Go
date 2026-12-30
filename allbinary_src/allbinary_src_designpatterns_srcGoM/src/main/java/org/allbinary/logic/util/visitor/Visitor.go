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

type Visitor struct {
javaDesktopSelf any

    NullUtil *NullUtil
}

// Implements VisitorInterface

// The Java class Visitor has subclasses so its variables are this interface
type IVisitor interface {
    Visitor_() *Visitor
    Visit(anyType any) any
}

func (this *Visitor) Visitor_() *Visitor {
    return this
}

var Visitor_Instance IVisitor 

func (this *Visitor) initFields() {
    this.NullUtil = NullUtil_GetInstance()
}

func NewVisitor() *Visitor {
javaObject := new(Visitor)
 return JavaInit_NewVisitor(javaObject, javaObject) }
func JavaInit_NewVisitor(this *Visitor, javaSelf any) *Visitor {
this.javaDesktopSelf = javaSelf

Visitor_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *Visitor) Visit(anyType any) any {
        return this.NullUtil.NULL_OBJECT
}


func Visitor_GetInstance() IVisitor {
Visitor_EnsureInitialized()

        return (*Visitor_Instance_Access())
}

var Visitor_classInit JavaClassInit
func Visitor_EnsureInitialized() {
Visitor_classInit.Ensure(func() {
Visitor_Instance = NewVisitor()
})
}
func Visitor_Instance_Access() *IVisitor { Visitor_EnsureInitialized(); return &Visitor_Instance }

func (this *Visitor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *Visitor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
