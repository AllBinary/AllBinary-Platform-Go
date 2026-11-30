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

type InitializeCloud struct {
    LogUtil *LogUtil
}

var InitializeCloud_CLOUD string = "cloud/"
var InitializeCloud_CLOUD_UPDATE string = "cloudupdate/"

func (this *InitializeCloud) initFields() {
    this.LogUtil = LogUtil_GetInstance()
}


func NewInitializeCloud() *InitializeCloud {
    this := &InitializeCloud{}
    this.initFields()
    return this
}


func (this *InitializeCloud) Initialize(cloud string, overwriteNewer bool, overwriteAll bool, current int, total int) bool {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 bool) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put("Unable to copy installer files into cloud", this, "initialize()", e)
            tryControl1, tryResult1 = 1, false; return
                }
            }()
            if AbIOSystem_GetInstance().IsType("com.vobject.appengine.java.io") {
                var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
                stringBuffer.Append(URLGLOBALS_GetWebappPath())
                stringBuffer.Append(cloud)
                stringBuffer.Append(PATH_GLOBALS_GetInstance().DATA_PATH)
                var path IAbPath = NewAbPath(fmt.Sprint(stringBuffer), StringUtil_GetInstance().EMPTY_STRING); _ = path
                stringBuffer.Delete(0, stringBuffer.Length())
                stringBuffer.Append(URLGLOBALS_GetWebappPath())
                var realPath IAbPath = NewAbPath(fmt.Sprint(stringBuffer), StringUtil_GetInstance().EMPTY_STRING); _ = realPath
                var file *AbFile = AbFile_CreateAbFileFromAbPath(path); _ = file
                var fileBasicArrayList IBasicArrayList = Directory_GetInstance().Search(file, true); _ = fileBasicArrayList
                var size int = fileBasicArrayList.Size(); _ = size
                stringBuffer.Delete(0, stringBuffer.Length())
                stringBuffer.Append("Searched: ")
                stringBuffer.Append(path.ToFileSystemString())
                stringBuffer.Append(" BasicArrayList: ")
                stringBuffer.Appendint(size)
                var portion int = size / total + 1; _ = portion
                var start int = portion * current; _ = start
                var end int = start + portion; _ = end
                if end > size {
                    end = size
                }
                stringBuffer.Append(" Section: ")
                stringBuffer.Appendint(start)
                stringBuffer.Append(" - ")
                stringBuffer.Appendint(end)
                this.LogUtil.PutF(fmt.Sprint(stringBuffer), this, "initialize()")
                var nextFile *AbFile; _ = nextFile
                for index := int(start); index < end; index++ {
                    nextFile = func() *AbFile { value := any(fileBasicArrayList.Get(index)); if value == nil { var zero *AbFile; return zero }; return value.(*AbFile) }()
                    if nextFile.IsDirectory() {
                    } else {
                        FileUtil_GetInstance().CopyToCloud(nextFile, path, realPath, cloud, overwriteNewer, overwriteAll)
                    }
                }
                this.LogUtil.PutF("Copied Files To Cloud", this, "initialize()")
            }
            tryControl1, tryResult1 = 1, true; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}

