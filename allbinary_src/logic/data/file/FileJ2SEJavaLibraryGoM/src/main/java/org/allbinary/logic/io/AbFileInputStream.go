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

type AbFileInputStream struct {
javaDesktopSelf any

    FileInputStream
}

// The Java class AbFileInputStream has subclasses so its variables are this interface
type IAbFileInputStream interface {
    IInputStream
    AbFileInputStream_() *AbFileInputStream
}

func (this *AbFileInputStream) AbFileInputStream_() *AbFileInputStream {
    return this
}



func NewAbFileInputStream(name string) *AbFileInputStream {
javaObject := new(AbFileInputStream)
 return JavaInit_NewAbFileInputStream(javaObject, javaObject, name) }
func JavaInit_NewAbFileInputStream(this *AbFileInputStream, javaSelf any, name string) *AbFileInputStream {
this.javaDesktopSelf = javaSelf

    
        this.FileInputStream = *NewFileInputStream(name)
    return this
}


// throws FileNotFoundException
func AbFileInputStream_CreateFromAbFile(file *AbFile) IAbFileInputStream {
        return NewAbFileInputStream(AbFileNativeUtil_Get(file).GetPath())
}


// throws FileNotFoundException
func AbFileInputStream_CreateFromFile(file *File) IAbFileInputStream {
        return NewAbFileInputStream(file.GetPath())
}


func (this *AbFileInputStream) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *AbFileInputStream) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
