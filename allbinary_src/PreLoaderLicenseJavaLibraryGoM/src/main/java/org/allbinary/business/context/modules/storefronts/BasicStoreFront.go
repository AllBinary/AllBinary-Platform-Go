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

type BasicStoreFront struct {
    Name string
    UserName string
    BasketName string
    HomeHostName string
    HomeHostNamePath string
    HostName string
    HostNamePath string
    TestHomeHostName string
    TestHomeHostNamePath string
    TestHostName string
    TestHostNamePath string
    ImagePath string
    StaticPath string
    CategoryPath string
    InventoryControl string
    SubStores string
    TagLocation string
    PackageLocation string
    Ftp string
    FtpPath string
    FtpUserName string
    FtpPassword string
    TestFtp string
    TestFtpPath string
    TestFtpUserName string
    TestFtpPassword string
    TimeCreated string
    LastModified string
}

// Implements BasicStoreFrontInterface


func (this *BasicStoreFront) initFields() {
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
}




// Java overloads of new BasicStoreFront
func NewBasicStoreFront(args ...any) *BasicStoreFront {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 0 {
            return NewBasicStoreFront_1()
        }
        if len(args) == 1 && Java_IsArg[*HashMap](args[0], pass) {
            return NewBasicStoreFront_2(Java_Arg[*HashMap](args[0]))
        }
    }
    panic("No Java overload of new BasicStoreFront for the arguments")
}
func NewBasicStoreFront_1() *BasicStoreFront {
    this := &BasicStoreFront{}
    this.initFields()
    return this
}


func NewBasicStoreFront_2(storeHashMap *HashMap) *BasicStoreFront {
    this := &BasicStoreFront{}
    this.initFields()
        var storeFrontData *StoreFrontData = StoreFrontData_GetInstance(); _ = storeFrontData
        this.Name = func() string { value := any(storeHashMap.Get(storeFrontData.NAME)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.UserName = func() string { value := any(storeHashMap.Get(UserData_USERNAME)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.BasketName = func() string { value := any(storeHashMap.Get(storeFrontData.NAME)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.HomeHostName = func() string { value := any(storeHashMap.Get(storeFrontData.HOMEHOSTNAME)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.HomeHostNamePath = func() string { value := any(storeHashMap.Get(storeFrontData.HOMEHOSTNAMEPATH)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.HostName = func() string { value := any(storeHashMap.Get(storeFrontData.HOSTNAME)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.HostNamePath = func() string { value := any(storeHashMap.Get(storeFrontData.HOSTNAMEPATH)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.TestHomeHostName = func() string { value := any(storeHashMap.Get(storeFrontData.TESTHOMEHOSTNAME)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.TestHomeHostNamePath = func() string { value := any(storeHashMap.Get(storeFrontData.TESTHOMEHOSTNAMEPATH)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.TestHostName = func() string { value := any(storeHashMap.Get(storeFrontData.TESTHOSTNAME)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.TestHostNamePath = func() string { value := any(storeHashMap.Get(storeFrontData.TESTHOSTNAMEPATH)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.ImagePath = func() string { value := any(storeHashMap.Get(storeFrontData.IMAGEPATH)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.StaticPath = func() string { value := any(storeHashMap.Get(storeFrontData.STATICPATH)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.CategoryPath = func() string { value := any(storeHashMap.Get(storeFrontData.CATEGORYPATH)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.InventoryControl = func() string { value := any(storeHashMap.Get(storeFrontData.INVENTORYCONTROL)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.SubStores = func() string { value := any(storeHashMap.Get(storeFrontData.SUBSTORES)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.TagLocation = func() string { value := any(storeHashMap.Get(storeFrontData.TAGLOCATION)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.PackageLocation = func() string { value := any(storeHashMap.Get(storeFrontData.PACKAGELOCATION)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.Ftp = func() string { value := any(storeHashMap.Get(storeFrontData.FTP)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.FtpPath = func() string { value := any(storeHashMap.Get(storeFrontData.FTPPATH)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.FtpUserName = func() string { value := any(storeHashMap.Get(storeFrontData.FTPUSERNAME)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.FtpPassword = func() string { value := any(storeHashMap.Get(storeFrontData.FTPPASSWORD)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.TestFtp = func() string { value := any(storeHashMap.Get(storeFrontData.TESTFTP)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.TestFtpPath = func() string { value := any(storeHashMap.Get(storeFrontData.TESTFTPPATH)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.TestFtpUserName = func() string { value := any(storeHashMap.Get(storeFrontData.TESTFTPUSERNAME)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.TestFtpPassword = func() string { value := any(storeHashMap.Get(storeFrontData.TESTFTPPASSWORD)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.TimeCreated = func() string { value := any(storeHashMap.Get(EntryData_GetInstance().TIMECREATED)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.LastModified = func() string { value := any(storeHashMap.Get(EntryData_GetInstance().LASTMODIFIED)); if value == nil { var zero string; return zero }; return value.(string) }()
    return this
}


func (this *BasicStoreFront) GetTestHtmlPath() string {
        return fmt.Sprint(org_Allbinary.Globals.URLGLOBALS.GetTestHtmlPath()) + this.GetCurrentHostNamePath()
}


func (this *BasicStoreFront) GetCurrentHostName() string {
        var location string = nil; _ = location
        if org_Allbinary.Globals.URLGLOBALS.IsTestingMode() {
            location = this.GetTestHostName()
        } else {
            location = this.GetHostName()
        }
        return location
}


func (this *BasicStoreFront) GetCurrentHostNamePath() string {
        var location string = nil; _ = location
        if org_Allbinary.Globals.URLGLOBALS.IsTestingMode() {
            location = this.GetTestHostNamePath()
        } else {
            location = this.GetHostNamePath()
        }
        return location
}


func (this *BasicStoreFront) GetCurrentHomeHostName() string {
        var location string = nil; _ = location
        if org_Allbinary.Globals.URLGLOBALS.IsTestingMode() {
            location = this.GetTestHomeHostName()
        } else {
            location = this.GetHomeHostName()
        }
        return location
}


func (this *BasicStoreFront) GetCurrentHomeHostNamePath() string {
        var location string = nil; _ = location
        if org_Allbinary.Globals.URLGLOBALS.IsTestingMode() {
            location = this.GetTestHomeHostNamePath()
        } else {
            location = this.GetHomeHostNamePath()
        }
        return location
}


func (this *BasicStoreFront) GetName() string {
        return this.Name
}


func (this *BasicStoreFront) GetUserName() string {
        return this.UserName
}


func (this *BasicStoreFront) GetBasketName() string {
        return this.BasketName
}


func (this *BasicStoreFront) GetHomeHostName() string {
        return this.HomeHostName
}


func (this *BasicStoreFront) GetHomeHostNamePath() string {
        return this.HomeHostNamePath
}


func (this *BasicStoreFront) GetHostName() string {
        return this.HostName
}


func (this *BasicStoreFront) GetHostNamePath() string {
        return this.HostNamePath
}


func (this *BasicStoreFront) GetTestHomeHostName() string {
        return this.TestHomeHostName
}


func (this *BasicStoreFront) GetTestHomeHostNamePath() string {
        return this.TestHomeHostNamePath
}


func (this *BasicStoreFront) GetTestHostName() string {
        return this.TestHostName
}


func (this *BasicStoreFront) GetTestHostNamePath() string {
        return this.TestHostNamePath
}


func (this *BasicStoreFront) GetStaticPath() string {
        return this.StaticPath
}


func (this *BasicStoreFront) GetCategoryPath() string {
        return this.CategoryPath
}


func (this *BasicStoreFront) GetInventoryControl() string {
        return this.InventoryControl
}


// throws Exception
func (this *BasicStoreFront) GetSubStores() IBasicArrayList {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 IBasicArrayList) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            panic(e)
                }
            }()
            var tokenizer *Tokenizer = NewTokenizer(CommonSeps_GetInstance().SEMICOLON); _ = tokenizer
            var subStoreVector IBasicArrayList = tokenizer.GetTokensFromString(this.SubStores, NewBasicArrayListD()); _ = subStoreVector
            tryControl1, tryResult1 = 1, subStoreVector; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


func (this *BasicStoreFront) GetTagLocation() string {
        return this.TagLocation
}


func (this *BasicStoreFront) GetPackageLocation() string {
        return this.PackageLocation
}


func (this *BasicStoreFront) GetFtp() string {
        return this.Ftp
}


func (this *BasicStoreFront) GetFtpUserName() string {
        return this.FtpUserName
}


func (this *BasicStoreFront) GetFtpPassword() string {
        return this.FtpPassword
}


func (this *BasicStoreFront) GetTestFtp() string {
        return this.TestFtp
}


func (this *BasicStoreFront) GetTestFtpUserName() string {
        return this.TestFtpUserName
}


func (this *BasicStoreFront) GetTestFtpPassword() string {
        return this.TestFtpPassword
}


func (this *BasicStoreFront) GetFtpPath() string {
        return this.FtpPath
}


func (this *BasicStoreFront) GetTestFtpPath() string {
        return this.TestFtpPath
}


func (this *BasicStoreFront) GetTimeCreated() string {
        return this.TimeCreated
}


func (this *BasicStoreFront) GetLastModified() string {
        return this.LastModified
}

