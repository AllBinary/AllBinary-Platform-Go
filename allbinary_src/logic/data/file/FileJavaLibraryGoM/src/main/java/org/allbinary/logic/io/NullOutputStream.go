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

type NullOutputStream struct {
    OutputStream
}

var NullOutputStream_NULL_OUTPUT_STREAM *NullOutputStream = NewNullOutputStream()

func NewNullOutputStream() *NullOutputStream {
    this := &NullOutputStream{}
    this.OutputStream = *NewOutputStream()
    return this
}


// throws IOException
func (this *NullOutputStream) Write_1(b int) {
}

// Java overloads of NullOutputStream.write
func (this *NullOutputStream) Write(args ...any) {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 1 && Java_IsArg[int](args[0], pass) {
            this.Write_1(Java_Arg[int](args[0]))
            return
        }
        if len(args) == 3 && Java_IsArg[[]int8](args[0], pass) && Java_IsArg[int](args[1], pass) && Java_IsArg[int](args[2], pass) {
            this.Write_2(Java_Arg[[]int8](args[0]), Java_Arg[int](args[1]), Java_Arg[int](args[2]))
            return
        }
    }
    this.OutputStream.Write(args...)
}


// throws IOException
func (this *NullOutputStream) Write_2(b []int8, off int, len_ int) {
}


func (this *NullOutputStream) Close() {
}

