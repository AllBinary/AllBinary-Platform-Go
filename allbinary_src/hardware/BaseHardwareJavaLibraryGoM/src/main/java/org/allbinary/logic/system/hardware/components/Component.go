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

type Component struct {
    Name string
}

// The Java class Component has subclasses so its variables are this interface
type IComponent interface {
    Component_() *Component
    ToString() string
}

func (this *Component) Component_() *Component {
    return this
}


func (this *Component) initFields() {
    
}


func NewComponent(componentName string) *Component {
javaObject := new(Component)
 return JavaInit_NewComponent(javaObject, javaObject, componentName) }
func JavaInit_NewComponent(this *Component, javaSelf any, componentName string) *Component {
    
    this.initFields()
        this.Name = componentName
    return this
}


func (this *Component) ToString() string {
        return this.Name
}

func (this *Component) String() string {
    return this.ToString()
}

