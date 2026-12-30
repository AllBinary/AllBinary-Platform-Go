/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type NullWriter struct {
    Writer
}

var NullWriter_NULL_WRITER *NullWriter 

func NewNullWriter() *NullWriter {
javaObject := new(NullWriter)
 return JavaInit_NewNullWriter(javaObject, javaObject) }
func JavaInit_NewNullWriter(this *NullWriter, javaSelf any) *NullWriter {
NullWriter_EnsureInitialized()

    
    this.Writer = *NewWriter()
    return this
}


// throws IOException
func (this *NullWriter) Write_1(c int) {
}

// Java overloads of NullWriter.write
func (this *NullWriter) Write(args ...any) {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 1 && Java_IsArg[int](args[0], pass) {
            this.Write_1(Java_Arg[int](args[0]))
            return
        }
        if len(args) == 3 && Java_IsArg[[]rune](args[0], pass) && Java_IsArg[int](args[1], pass) && Java_IsArg[int](args[2], pass) {
            this.Write_2(Java_Arg[[]rune](args[0]), Java_Arg[int](args[1]), Java_Arg[int](args[2]))
            return
        }
        if len(args) == 1 && Java_IsArg[string](args[0], pass) {
            this.Write_3(Java_Arg[string](args[0]))
            return
        }
        if len(args) == 3 && Java_IsArg[string](args[0], pass) && Java_IsArg[int](args[1], pass) && Java_IsArg[int](args[2], pass) {
            this.Write_4(Java_Arg[string](args[0]), Java_Arg[int](args[1]), Java_Arg[int](args[2]))
            return
        }
    }
    this.Writer.Write(args...)
}


// throws IOException
func (this *NullWriter) Write_2(cbuf []rune, off int, len_ int) {
}


// throws IOException
func (this *NullWriter) Write_3(str string) {
}


// throws IOException
func (this *NullWriter) Write_4(str string, off int, len_ int) {
}


// throws IOException
func (this *NullWriter) Flush() {
}


// throws IOException
func (this *NullWriter) Close() {
}


var NullWriter_classInit JavaClassInit
func NullWriter_EnsureInitialized() {
NullWriter_classInit.Ensure(func() {
NullWriter_NULL_WRITER = NewNullWriter()
})
}
func NullWriter_NULL_WRITER_Access() **NullWriter { NullWriter_EnsureInitialized(); return &NullWriter_NULL_WRITER }
