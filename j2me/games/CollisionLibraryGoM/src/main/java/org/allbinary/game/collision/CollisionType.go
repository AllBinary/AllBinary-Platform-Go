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

type CollisionType struct {
    Name string
}


func (this *CollisionType) initFields() {
    
}


func NewCollisionType(name string) *CollisionType {
javaObject := new(CollisionType)
 return JavaInit_NewCollisionType(javaObject, javaObject, name) }
func JavaInit_NewCollisionType(this *CollisionType, javaSelf any, name string) *CollisionType {
    
    this.initFields()
        this.Name = name
    return this
}


func (this *CollisionType) ToString() string {
        return this.Name
}

func (this *CollisionType) String() string {
    return this.ToString()
}
