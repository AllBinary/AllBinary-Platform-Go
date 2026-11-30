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

type PaymentGateway struct {
    StoreName string
    Name string
    Enable string
    PaymentMethod string
    Mode string
    TestProtocol string
    TestServer string
    TestPort string
    TestPath string
    ServerProtocol string
    Server string
    ServerPort string
    ServerPath string
    Timeout string
    UserName string
    Password string
    ProxyProtocol string
    ProxyServer string
    ProxyPort string
    ProxyPath string
    ProxyUserName string
    ProxyPassword string
    ProxyTimeout string
    Special1 string
    Special2 string
    Special3 string
    Special4 string
    Special5 string
    Special6 string
    Special7 string
    Special8 string
    Special9 string
    LastModified string
    TimeEntered string
}

// Implements PaymentGatewayInterface

// The Java class PaymentGateway has subclasses so its variables are this interface
type IPaymentGateway interface {
    PaymentGateway_() *PaymentGateway
    GetFormData(hashMap *HashMap)
    GetStoreName() string
    GetName() string
    GetEnable() string
    GetPaymentMethod() string
    GetMode() string
    GetTestProtocol() string
    GetTestServer() string
    GetTestPort() string
    GetTestPath() string
    GetServerProtocol() string
    GetServer() string
    GetServerPort() string
    GetServerPath() string
    GetUserName() string
    GetPassword() string
    GetProxyProtocol() string
    GetProxyServer() string
    GetProxyPath() string
    GetProxyPort() string
    GetProxyUserName() string
    GetProxyPassword() string
    GetTimeout() string
    GetProxyTimeout() string
    GetSpecial1() string
    GetSpecial2() string
    GetSpecial3() string
    GetSpecial4() string
    GetSpecial5() string
    GetSpecial6() string
    GetSpecial7() string
    GetSpecial8() string
    GetSpecial9() string
    GetLastModified() string
    GetTimeEntered() string
    SetEnable(value string)
    SetStoreName(value string)
    SetName(value string)
    SetPaymentMethod(value string)
    SetMode(value string)
    SetTestProtocol(value string)
    SetTestServer(value string)
    SetTestPort(value string)
    SetTestPath(value string)
    SetServerProtocol(value string)
    SetServer(value string)
    SetServerPort(value string)
    SetServerPath(value string)
    SetTimeout(value string)
    SetUserName(value string)
    SetPassword(value string)
    SetProxyProtocol(value string)
    SetProxyServer(value string)
    SetProxyPort(value string)
    SetProxyPath(value string)
    SetProxyUserName(value string)
    SetProxyPassword(value string)
    SetProxyTimeout(value string)
    SetSpecial1(value string)
    SetSpecial2(value string)
    SetSpecial3(value string)
    SetSpecial4(value string)
    SetSpecial5(value string)
    SetSpecial6(value string)
    SetSpecial7(value string)
    SetSpecial8(value string)
    SetSpecial9(value string)
    SetLastModified(value string)
    SetTimeEntered(value string)
    ToHashMap(args ...any) *HashMap
    ToVector(args ...any) IBasicArrayList
    GetKey() any
}

func (this *PaymentGateway) PaymentGateway_() *PaymentGateway {
    return this
}


func (this *PaymentGateway) initFields() {
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
}


func NewPaymentGateway(hashMap *HashMap) *PaymentGateway {
    this := &PaymentGateway{}
    this.initFields()
        this.GetFormData(hashMap)
    return this
}


func (this *PaymentGateway) GetFormData(hashMap *HashMap) {
        var stringUtil *StringUtil = StringUtil_GetInstance(); _ = stringUtil
        var empty string = stringUtil.EMPTY_STRING; _ = empty
        this.StoreName = func() string { value := any(hashMap.Get(StoreFrontData_GetInstance().NAME)); if value == nil { var zero string; return zero }; return value.(string) }()
        this.Name = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_NAME))); if value == nil { var zero string; return zero }; return value.(string) }()
        this.Enable = stringUtil.GetNonNull(func() string { value := any(hashMap.Get(EntryData_GetInstance().ENABLE)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.PaymentMethod = stringUtil.GetNonNull(func() string { value := any(hashMap.Get(PaymentData_METHOD)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.Mode = stringUtil.GetNonNull(func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_MODE))); if value == nil { var zero string; return zero }; return value.(string) }())
        this.TestProtocol = stringUtil.GetNonNull(func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_TESTPROTOCOL))); if value == nil { var zero string; return zero }; return value.(string) }())
        this.TestServer = stringUtil.GetNonNull(func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_TESTSERVER))); if value == nil { var zero string; return zero }; return value.(string) }())
        this.TestPort = stringUtil.GetNonNull(func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_TESTPORT))); if value == nil { var zero string; return zero }; return value.(string) }())
        this.TestPath = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_TESTPATH))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.TestPath == "" {
            this.TestPath = empty
        }
        this.ServerProtocol = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SERVERPROTOCOL))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.ServerProtocol == "" {
            this.ServerProtocol = empty
        }
        this.Server = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SERVER))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.Server == "" {
            this.Server = empty
        }
        this.ServerPort = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SERVERPORT))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.ServerPort == "" {
            this.ServerPort = empty
        }
        this.ServerPath = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SERVERPATH))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.ServerPath == "" {
            this.ServerPath = empty
        }
        this.UserName = func() string { value := any(hashMap.Get(UserData_USERNAME)); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.UserName == "" {
            this.UserName = empty
        }
        this.Password = func() string { value := any(hashMap.Get(UserData_PASSWORD)); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.Password == "" {
            this.Password = empty
        }
        this.Timeout = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_TIMEOUT))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.Timeout == "" {
            this.Timeout = empty
        }
        this.ProxyProtocol = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_PROXYPROTOCOL))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.ProxyProtocol == "" {
            this.ProxyProtocol = empty
        }
        this.ProxyServer = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_PROXYSERVER))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.ProxyServer == "" {
            this.ProxyServer = empty
        }
        this.ProxyPort = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_PROXYPORT))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.ProxyPort == "" {
            this.ProxyPort = empty
        }
        this.ProxyPath = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_PROXYPATH))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.ProxyPath == "" {
            this.ProxyPath = empty
        }
        this.ProxyUserName = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_PROXYUSERNAME))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.ProxyUserName == "" {
            this.ProxyUserName = empty
        }
        this.ProxyPassword = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_PROXYPASSWORD))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.ProxyPassword == "" {
            this.ProxyPassword = empty
        }
        this.ProxyTimeout = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_PROXYTIMEOUT))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.ProxyTimeout == "" {
            this.ProxyTimeout = empty
        }
        this.Special1 = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SPECIAL1))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.Special1 == "" {
            this.Special1 = empty
        }
        this.Special2 = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SPECIAL2))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.Special2 == "" {
            this.Special2 = empty
        }
        this.Special3 = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SPECIAL3))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.Special3 == "" {
            this.Special3 = empty
        }
        this.Special4 = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SPECIAL4))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.Special4 == "" {
            this.Special4 = empty
        }
        this.Special5 = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SPECIAL5))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.Special5 == "" {
            this.Special5 = empty
        }
        this.Special6 = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SPECIAL6))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.Special6 == "" {
            this.Special6 = empty
        }
        this.Special7 = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SPECIAL7))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.Special7 == "" {
            this.Special7 = empty
        }
        this.Special8 = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SPECIAL8))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.Special8 == "" {
            this.Special8 = empty
        }
        this.Special9 = func() string { value := any(hashMap.Get(fmt.Sprint(PaymentGatewayData_SPECIAL9))); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.Special9 == "" {
            this.Special9 = empty
        }
        this.LastModified = func() string { value := any(hashMap.Get(EntryData_GetInstance().LASTMODIFIED)); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.LastModified == "" {
            this.LastModified = empty
        }
        this.TimeEntered = func() string { value := any(hashMap.Get(EntryData_GetInstance().TIMECREATED)); if value == nil { var zero string; return zero }; return value.(string) }()
        if this.TimeEntered == "" {
            this.TimeEntered = empty
        }
}


func (this *PaymentGateway) GetStoreName() string {
        return this.StoreName
}


func (this *PaymentGateway) GetName() string {
        return this.Name
}


func (this *PaymentGateway) GetEnable() string {
        return this.Enable
}


func (this *PaymentGateway) GetPaymentMethod() string {
        return this.PaymentMethod
}


func (this *PaymentGateway) GetMode() string {
        return this.Mode
}


func (this *PaymentGateway) GetTestProtocol() string {
        return this.TestProtocol
}


func (this *PaymentGateway) GetTestServer() string {
        return this.TestServer
}


func (this *PaymentGateway) GetTestPort() string {
        return this.TestPort
}


func (this *PaymentGateway) GetTestPath() string {
        return this.TestPath
}


func (this *PaymentGateway) GetServerProtocol() string {
        return this.ServerProtocol
}


func (this *PaymentGateway) GetServer() string {
        return this.Server
}


func (this *PaymentGateway) GetServerPort() string {
        return this.ServerPort
}


func (this *PaymentGateway) GetServerPath() string {
        return this.ServerPath
}


func (this *PaymentGateway) GetUserName() string {
        return this.UserName
}


func (this *PaymentGateway) GetPassword() string {
        return this.Password
}


func (this *PaymentGateway) GetProxyProtocol() string {
        return this.ProxyProtocol
}


func (this *PaymentGateway) GetProxyServer() string {
        return this.ProxyServer
}


func (this *PaymentGateway) GetProxyPath() string {
        return this.ProxyPath
}


func (this *PaymentGateway) GetProxyPort() string {
        return this.ProxyPort
}


func (this *PaymentGateway) GetProxyUserName() string {
        return this.ProxyUserName
}


func (this *PaymentGateway) GetProxyPassword() string {
        return this.ProxyPassword
}


func (this *PaymentGateway) GetTimeout() string {
        return this.Timeout
}


func (this *PaymentGateway) GetProxyTimeout() string {
        return this.ProxyTimeout
}


func (this *PaymentGateway) GetSpecial1() string {
        return this.Special1
}


func (this *PaymentGateway) GetSpecial2() string {
        return this.Special2
}


func (this *PaymentGateway) GetSpecial3() string {
        return this.Special3
}


func (this *PaymentGateway) GetSpecial4() string {
        return this.Special4
}


func (this *PaymentGateway) GetSpecial5() string {
        return this.Special5
}


func (this *PaymentGateway) GetSpecial6() string {
        return this.Special6
}


func (this *PaymentGateway) GetSpecial7() string {
        return this.Special7
}


func (this *PaymentGateway) GetSpecial8() string {
        return this.Special8
}


func (this *PaymentGateway) GetSpecial9() string {
        return this.Special9
}


func (this *PaymentGateway) GetLastModified() string {
        return this.LastModified
}


func (this *PaymentGateway) GetTimeEntered() string {
        return this.TimeEntered
}


func (this *PaymentGateway) SetEnable(value string) {
        this.Enable = value
}


func (this *PaymentGateway) SetStoreName(value string) {
        this.StoreName = value
}


func (this *PaymentGateway) SetName(value string) {
        this.Name = value
}


func (this *PaymentGateway) SetPaymentMethod(value string) {
        this.PaymentMethod = value
}


func (this *PaymentGateway) SetMode(value string) {
        this.Mode = value
}


func (this *PaymentGateway) SetTestProtocol(value string) {
        this.TestProtocol = value
}


func (this *PaymentGateway) SetTestServer(value string) {
        this.TestServer = value
}


func (this *PaymentGateway) SetTestPort(value string) {
        this.TestPort = value
}


func (this *PaymentGateway) SetTestPath(value string) {
        this.TestPath = value
}


func (this *PaymentGateway) SetServerProtocol(value string) {
        this.ServerProtocol = value
}


func (this *PaymentGateway) SetServer(value string) {
        this.Server = value
}


func (this *PaymentGateway) SetServerPort(value string) {
        this.ServerPort = value
}


func (this *PaymentGateway) SetServerPath(value string) {
        this.ServerPath = value
}


func (this *PaymentGateway) SetTimeout(value string) {
        this.Timeout = value
}


func (this *PaymentGateway) SetUserName(value string) {
        this.UserName = value
}


func (this *PaymentGateway) SetPassword(value string) {
        this.Password = value
}


func (this *PaymentGateway) SetProxyProtocol(value string) {
        this.ProxyProtocol = value
}


func (this *PaymentGateway) SetProxyServer(value string) {
        this.ProxyServer = value
}


func (this *PaymentGateway) SetProxyPort(value string) {
        this.ProxyPort = value
}


func (this *PaymentGateway) SetProxyPath(value string) {
        this.ProxyPath = value
}


func (this *PaymentGateway) SetProxyUserName(value string) {
        this.ProxyUserName = value
}


func (this *PaymentGateway) SetProxyPassword(value string) {
        this.ProxyPassword = value
}


func (this *PaymentGateway) SetProxyTimeout(value string) {
        this.ProxyTimeout = value
}


func (this *PaymentGateway) SetSpecial1(value string) {
        this.Special1 = value
}


func (this *PaymentGateway) SetSpecial2(value string) {
        this.Special2 = value
}


func (this *PaymentGateway) SetSpecial3(value string) {
        this.Special3 = value
}


func (this *PaymentGateway) SetSpecial4(value string) {
        this.Special4 = value
}


func (this *PaymentGateway) SetSpecial5(value string) {
        this.Special5 = value
}


func (this *PaymentGateway) SetSpecial6(value string) {
        this.Special6 = value
}


func (this *PaymentGateway) SetSpecial7(value string) {
        this.Special7 = value
}


func (this *PaymentGateway) SetSpecial8(value string) {
        this.Special8 = value
}


func (this *PaymentGateway) SetSpecial9(value string) {
        this.Special9 = value
}


func (this *PaymentGateway) SetLastModified(value string) {
        this.LastModified = value
}


func (this *PaymentGateway) SetTimeEntered(value string) {
        this.TimeEntered = value
}


// throws Exception
func (this *PaymentGateway) ToHashMap_1() *HashMap {
        return this.ToHashMap(true)
}

// Java overloads of PaymentGateway.toHashMap
func (this *PaymentGateway) ToHashMap(args ...any) *HashMap {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 0 {
            return this.ToHashMap_1()
        }
        if len(args) == 1 && Java_IsArg[bool](args[0], pass) {
            return this.ToHashMap_2(Java_Arg[bool](args[0]))
        }
    }
    panic("No Java overload of PaymentGateway.toHashMap for the arguments")
}


// throws Exception
func (this *PaymentGateway) ToHashMap_2(isEncrypted bool) *HashMap {
        var paymentGatewayHashMap *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = paymentGatewayHashMap
        paymentGatewayHashMap.Put(EntryData_GetInstance().ENABLE, this.Enable)
        paymentGatewayHashMap.Put(StoreFrontData_GetInstance().NAME, this.StoreName)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_NAME), this.GetName())
        paymentGatewayHashMap.Put(PaymentData_METHOD, this.PaymentMethod)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_MODE), this.Mode)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_TESTPROTOCOL), this.TestProtocol)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_TESTSERVER), this.TestServer)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_TESTPORT), this.TestPort)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_TESTPATH), this.TestPath)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SERVERPROTOCOL), this.ServerProtocol)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SERVER), this.Server)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SERVERPORT), this.ServerPort)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SERVERPATH), this.ServerPath)
        if isEncrypted {
            var superCrypt *SuperCrypt = NewSuperCrypt(PaymentGatewayData_CRYPTNUM); _ = superCrypt
            paymentGatewayHashMap.Put(UserData_USERNAME, superCrypt.Encrypt(this.UserName))
            paymentGatewayHashMap.Put(UserData_PASSWORD, superCrypt.Encrypt(this.Password))
        } else {
            paymentGatewayHashMap.Put(UserData_USERNAME, this.UserName)
            paymentGatewayHashMap.Put(UserData_PASSWORD, this.Password)
        }
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_TIMEOUT), this.Timeout)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_PROXYPROTOCOL), this.ProxyProtocol)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_PROXYSERVER), this.ProxyServer)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_PROXYPORT), this.ProxyPort)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_PROXYPATH), this.ProxyPath)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_PROXYUSERNAME), this.ProxyUserName)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_PROXYPASSWORD), this.ProxyPassword)
        paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_PROXYTIMEOUT), this.ProxyTimeout)
        if isEncrypted {
            var superCrypt *SuperCrypt = NewSuperCrypt(PaymentGatewayData_CRYPTNUM); _ = superCrypt
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL1), superCrypt.Encrypt(this.Special1))
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL2), superCrypt.Encrypt(this.Special2))
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL3), superCrypt.Encrypt(this.Special3))
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL4), superCrypt.Encrypt(this.Special4))
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL5), superCrypt.Encrypt(this.Special5))
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL6), superCrypt.Encrypt(this.Special6))
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL7), superCrypt.Encrypt(this.Special7))
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL8), superCrypt.Encrypt(this.Special8))
        } else {
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL1), this.Special1)
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL2), this.Special2)
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL3), this.Special3)
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL4), this.Special4)
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL5), this.Special5)
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL6), this.Special6)
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL7), this.Special7)
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL8), this.Special8)
            paymentGatewayHashMap.Put(fmt.Sprint(PaymentGatewayData_SPECIAL9), this.Special9)
        }
        paymentGatewayHashMap.Put(EntryData_GetInstance().LASTMODIFIED, this.LastModified)
        return paymentGatewayHashMap
}


func (this *PaymentGateway) ToVector_1() IBasicArrayList {
        return this.ToVector(true)
}

// Java overloads of PaymentGateway.toVector
func (this *PaymentGateway) ToVector(args ...any) IBasicArrayList {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 0 {
            return this.ToVector_1()
        }
        if len(args) == 1 && Java_IsArg[bool](args[0], pass) {
            return this.ToVector_2(Java_Arg[bool](args[0]))
        }
    }
    panic("No Java overload of PaymentGateway.toVector for the arguments")
}


func (this *PaymentGateway) ToVector_2(isEncrypted bool) IBasicArrayList {
        var updateVector IBasicArrayList = NewBasicArrayListD(); _ = updateVector
        updateVector.Add(this.Enable)
        updateVector.Add(this.StoreName)
        updateVector.Add(this.GetName())
        updateVector.Add(this.PaymentMethod)
        updateVector.Add(this.Mode)
        updateVector.Add(this.TestProtocol)
        updateVector.Add(this.TestServer)
        updateVector.Add(this.TestPort)
        updateVector.Add(this.TestPath)
        updateVector.Add(this.ServerProtocol)
        updateVector.Add(this.Server)
        updateVector.Add(this.ServerPort)
        updateVector.Add(this.ServerPath)
        if isEncrypted {
            var superCrypt *SuperCrypt = NewSuperCrypt(PaymentGatewayData_CRYPTNUM); _ = superCrypt
            updateVector.Add(superCrypt.Encrypt(this.UserName))
            updateVector.Add(superCrypt.Encrypt(this.Password))
        } else {
            updateVector.Add(this.UserName)
            updateVector.Add(this.Password)
        }
        updateVector.Add(this.Timeout)
        updateVector.Add(this.ProxyProtocol)
        updateVector.Add(this.ProxyServer)
        updateVector.Add(this.ProxyPort)
        updateVector.Add(this.ProxyPath)
        updateVector.Add(this.ProxyUserName)
        updateVector.Add(this.ProxyPassword)
        updateVector.Add(this.ProxyTimeout)
        if isEncrypted {
            var superCrypt *SuperCrypt = NewSuperCrypt(PaymentGatewayData_CRYPTNUM); _ = superCrypt
            updateVector.Add(superCrypt.Encrypt(this.Special1))
            updateVector.Add(superCrypt.Encrypt(this.Special2))
            updateVector.Add(superCrypt.Encrypt(this.Special3))
            updateVector.Add(superCrypt.Encrypt(this.Special4))
            updateVector.Add(superCrypt.Encrypt(this.Special5))
            updateVector.Add(superCrypt.Encrypt(this.Special6))
            updateVector.Add(superCrypt.Encrypt(this.Special7))
            updateVector.Add(superCrypt.Encrypt(this.Special8))
            updateVector.Add(superCrypt.Encrypt(this.Special9))
        } else {
            updateVector.Add(this.Special1)
            updateVector.Add(this.Special2)
            updateVector.Add(this.Special3)
            updateVector.Add(this.Special4)
            updateVector.Add(this.Special5)
            updateVector.Add(this.Special6)
            updateVector.Add(this.Special7)
            updateVector.Add(this.Special8)
            updateVector.Add(this.Special9)
        }
        return updateVector
}


// throws Exception
func (this *PaymentGateway) GetKey() any {
        return func() any { value := any(NewPaymentGatewayPrimaryKey(this.GetStoreName(), this.GetName())); if value == nil { var zero any; return zero }; return value.(any) }()
}

