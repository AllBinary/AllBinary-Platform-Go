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

type AbFile struct {
    File *File
}

// Implements AbFileInterface

var AbFile_NULL_FILE *AbFile 

func (this *AbFile) initFields() {
    
}


// throws Exception
func AbFile_CreateAbFileWithChild(file *AbFile, childPathName string) *AbFile {
AbFile_EnsureInitialized()

        return NewAbFile(NewFile(file.GetFile(), childPathName))
}


// throws Exception
func AbFile_CreateAbFile(filePath string) *AbFile {
AbFile_EnsureInitialized()

        return NewAbFile(NewFile(NewAbPath(filePath, StringUtil_GetInstance().EMPTY_STRING).ToFileSystemString()))
}


// throws Exception
func AbFile_CreateAbFilePathAndName(filePath string, fileName string) *AbFile {
AbFile_EnsureInitialized()

        return NewAbFile(NewFile(NewAbPath(filePath, StringUtil_GetInstance().EMPTY_STRING).ToFileSystemString(), fileName))
}


func AbFile_CreateAbFileFromAbPath(abPath IAbPath) *AbFile {
abPath = JavaDesktopDynamic(abPath)

AbFile_EnsureInitialized()

        return NewAbFile(NewFile(abPath.ToFileSystemString()))
}


func AbFile_CreateAbFileFromRawPath(filePath string) *AbFile {
AbFile_EnsureInitialized()

        return NewAbFile(NewFile(filePath))
}


func NewAbFile(file *File) *AbFile {
javaObject := new(AbFile)
 return JavaInit_NewAbFile(javaObject, javaObject, file) }
func JavaInit_NewAbFile(this *AbFile, javaSelf any, file *File) *AbFile {
AbFile_EnsureInitialized()

    
    this.initFields()
        this.File = file
    return this
}


func (this *AbFile) GetFile() *File {
        return this.File
}


func (this *AbFile) GetName() string {
        return this.File.GetName()
}


func (this *AbFile) GetParent() string {
        return this.File.GetParent()
}


func (this *AbFile) GetParentFile() any {
        return this.File.GetParentFile()
}


func (this *AbFile) GetPath() string {
        return this.File.GetPath()
}


func (this *AbFile) IsAbsolute() bool {
        return this.File.IsAbsolute()
}


func (this *AbFile) GetAbsolutePath() string {
        return this.File.GetAbsolutePath()
}


func (this *AbFile) GetAbsoluteFile() any {
        return this.File.GetAbsoluteFile()
}


// throws IOException
func (this *AbFile) GetCanonicalPath() string {
        return this.File.GetCanonicalPath()
}


// throws IOException
func (this *AbFile) GetCanonicalFile() any {
        return this.File.GetCanonicalFile()
}


func (this *AbFile) ToURI() *URI {
        return this.File.ToURI()
}


func (this *AbFile) CanRead() bool {
        return this.File.CanRead()
}


func (this *AbFile) CanWrite() bool {
        return this.File.CanWrite()
}


func (this *AbFile) Exists() bool {
        return this.File.Exists()
}


func (this *AbFile) IsDirectory() bool {
        return this.File.IsDirectory()
}


func (this *AbFile) IsFile() bool {
        return this.File.IsFile()
}


func (this *AbFile) IsHidden() bool {
        return this.File.IsHidden()
}


func (this *AbFile) LastModified() int64 {
        return this.File.LastModified()
}


func (this *AbFile) Length() int64 {
        return int64(this.File.Length())
}


// throws IOException
func (this *AbFile) CreateNewFile() bool {
        return this.File.CreateNewFile()
}


// throws IOException
func (this *AbFile) Delete() bool {
        return this.File.Delete()
}


func (this *AbFile) DeleteOnExit() {
        this.File.DeleteOnExit()
}


func (this *AbFile) List() []string {
        return this.File.List()
}


func (this *AbFile) ListWithFilter(filter FilenameFilter) []string {
        return this.File.List(filter)
}


func (this *AbFile) ListFiles() []any {
        return func() []any { value := any(this.File.ListFiles()); if value == nil { var zero []any; return zero }; return value.([]any) }()
}


func (this *AbFile) ListFilesFileNameFilter(filter FilenameFilter) []any {
        return func() []any { value := any(this.File.ListFiles(filter)); if value == nil { var zero []any; return zero }; return value.([]any) }()
}


func (this *AbFile) ListFilesFileFilter(filter FileFilter) []any {
        return func() []any { value := any(this.File.ListFiles(filter)); if value == nil { var zero []any; return zero }; return value.([]any) }()
}


func (this *AbFile) Mkdir() bool {
        return this.File.Mkdir()
}


func (this *AbFile) Mkdirs() bool {
        return this.File.Mkdirs()
}


func (this *AbFile) RenameTo(dest *AbFile) bool {
        return this.File.RenameTo(dest.GetFile())
}


func (this *AbFile) SetLastModified(time int64) bool {
        return this.File.SetLastModified(time)
}


func (this *AbFile) SetReadOnly() bool {
        return this.File.SetReadOnly()
}


func (this *AbFile) SetWritable_1(writable bool, ownerOnly bool) bool {
        return this.File.SetExecutable(writable, ownerOnly)
}

// Java overloads of AbFile.setWritable
func (this *AbFile) SetWritable(args ...any) bool {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 2 && Java_IsArg[bool](args[0], pass) && Java_IsArg[bool](args[1], pass) {
            return this.SetWritable_1(Java_Arg[bool](args[0]), Java_Arg[bool](args[1]))
        }
        if len(args) == 1 && Java_IsArg[bool](args[0], pass) {
            return this.SetWritable_2(Java_Arg[bool](args[0]))
        }
    }
    panic("No Java overload of AbFile.setWritable for the arguments")
}


func (this *AbFile) SetWritable_2(writable bool) bool {
        return this.File.SetWritable(writable)
}


func (this *AbFile) SetReadable_1(readable bool, ownerOnly bool) bool {
        return this.File.SetReadable(readable, ownerOnly)
}

// Java overloads of AbFile.setReadable
func (this *AbFile) SetReadable(args ...any) bool {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 2 && Java_IsArg[bool](args[0], pass) && Java_IsArg[bool](args[1], pass) {
            return this.SetReadable_1(Java_Arg[bool](args[0]), Java_Arg[bool](args[1]))
        }
        if len(args) == 1 && Java_IsArg[bool](args[0], pass) {
            return this.SetReadable_2(Java_Arg[bool](args[0]))
        }
    }
    panic("No Java overload of AbFile.setReadable for the arguments")
}


func (this *AbFile) SetReadable_2(readable bool) bool {
        return this.File.SetReadable(readable)
}


func (this *AbFile) SetExecutable_1(executable bool, ownerOnly bool) bool {
        return this.File.SetExecutable(executable, ownerOnly)
}

// Java overloads of AbFile.setExecutable
func (this *AbFile) SetExecutable(args ...any) bool {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 2 && Java_IsArg[bool](args[0], pass) && Java_IsArg[bool](args[1], pass) {
            return this.SetExecutable_1(Java_Arg[bool](args[0]), Java_Arg[bool](args[1]))
        }
        if len(args) == 1 && Java_IsArg[bool](args[0], pass) {
            return this.SetExecutable_2(Java_Arg[bool](args[0]))
        }
    }
    panic("No Java overload of AbFile.setExecutable for the arguments")
}


func (this *AbFile) SetExecutable_2(executable bool) bool {
        return this.File.SetExecutable(executable)
}


func (this *AbFile) CanExecute() bool {
        return this.File.CanExecute()
}


func (this *AbFile) GetTotalSpace() int64 {
        return this.File.GetTotalSpace()
}


func (this *AbFile) GetFreeSpace() int64 {
        return this.File.GetFreeSpace()
}


func (this *AbFile) GetUsableSpace() int64 {
        return this.File.GetUsableSpace()
}


func (this *AbFile) CompareTo(pathname *File) int {
        return this.File.CompareTo(pathname)
}


func (this *AbFile) Equals(obj any) bool {
        return TsUtil_GetInstance().EqualsNotstring(this.File, obj)
}


func (this *AbFile) HashCode() int {
        return Java_HashCode(this.File)
}


func (this *AbFile) ToString() string {
        return JavaDesktopString(this.File)
}

func (this *AbFile) String() string {
    return this.ToString()
}


var AbFile_classInit JavaClassInit
func AbFile_EnsureInitialized() {
AbFile_classInit.Ensure(func() {
AbFile_NULL_FILE = AbFile_CreateAbFileFromRawPath(StringUtil_GetInstance().EMPTY_STRING)
})
}
func AbFile_NULL_FILE_Access() **AbFile { AbFile_EnsureInitialized(); return &AbFile_NULL_FILE }
