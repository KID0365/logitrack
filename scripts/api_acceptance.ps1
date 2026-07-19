param(
    [string]$BaseUrl = "http://localhost:8080"
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"
$OutputEncoding = New-Object System.Text.UTF8Encoding($false)
[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false)

Add-Type -AssemblyName System.Net.Http

$BaseUrl = $BaseUrl.TrimEnd("/")
$script:HttpClient = New-Object System.Net.Http.HttpClient
$script:HttpClient.Timeout = [TimeSpan]::FromSeconds(30)
$script:Passed = 0
$script:Failed = 0
$script:WarehouseId = $null
$script:WarehouseName = $null
$script:OrderId = $null
$script:TrackingNo = $null

function Invoke-ApiRequest {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Method,

        [Parameter(Mandatory = $true)]
        [string]$Path,

        [object]$Body = $null
    )

    $request = New-Object System.Net.Http.HttpRequestMessage
    $request.Method = New-Object System.Net.Http.HttpMethod($Method.ToUpperInvariant())
    $request.RequestUri = New-Object System.Uri("$BaseUrl$Path")

    if ($null -ne $Body) {
        $jsonBody = $Body | ConvertTo-Json -Depth 10 -Compress
        $request.Content = New-Object System.Net.Http.StringContent(
            $jsonBody,
            [System.Text.Encoding]::UTF8,
            "application/json"
        )
    }

    $response = $null
    try {
        $response = $script:HttpClient.SendAsync($request).GetAwaiter().GetResult()
        $content = $response.Content.ReadAsStringAsync().GetAwaiter().GetResult()
        $json = $null

        if (-not [string]::IsNullOrWhiteSpace($content)) {
            try {
                $json = $content | ConvertFrom-Json
            }
            catch {
                throw "Response is not valid JSON. HTTP $([int]$response.StatusCode)."
            }
        }

        $requestId = $null
        if ($response.Headers.Contains("X-Request-ID")) {
            $requestId = [string]::Join(
                ",",
                $response.Headers.GetValues("X-Request-ID")
            )
        }

        return [PSCustomObject]@{
            StatusCode = [int]$response.StatusCode
            Json       = $json
            RequestId  = $requestId
        }
    }
    finally {
        $request.Dispose()
        if ($null -ne $response) {
            $response.Dispose()
        }
    }
}

function Get-BusinessCode {
    param([object]$Response)

    if ($null -eq $Response -or $null -eq $Response.Json) {
        return "n/a"
    }

    $codeProperty = $Response.Json.PSObject.Properties["code"]
    if ($null -eq $codeProperty) {
        return "n/a"
    }

    return $codeProperty.Value
}

function Assert-ApiStatus {
    param(
        [object]$Response,
        [int]$ExpectedStatus,
        [int]$ExpectedCode
    )

    $actualCode = Get-BusinessCode -Response $Response
    if ($Response.StatusCode -ne $ExpectedStatus) {
        throw "Expected HTTP $ExpectedStatus, got $($Response.StatusCode); business code: $actualCode."
    }
    if ($actualCode -ne $ExpectedCode) {
        throw "Expected business code $ExpectedCode, got $actualCode; HTTP: $($Response.StatusCode)."
    }
}

function Assert-Equal {
    param(
        [object]$Actual,
        [object]$Expected,
        [string]$Label
    )

    if ($Actual -ne $Expected) {
        throw "$Label expected '$Expected', got '$Actual'."
    }
}

function Assert-True {
    param(
        [bool]$Condition,
        [string]$Message
    )

    if (-not $Condition) {
        throw $Message
    }
}

function Invoke-Test {
    param(
        [string]$Name,
        [scriptblock]$TestBody
    )

    Write-Host "[TEST] $Name"
    try {
        & $TestBody
        $script:Passed++
        Write-Host "[PASS] $Name" -ForegroundColor Green
    }
    catch {
        $script:Failed++
        Write-Host "[FAIL] $Name" -ForegroundColor Red
        Write-Host "       $($_.Exception.Message)" -ForegroundColor Red
        Write-Host ""
        Write-Host "API acceptance failed."
        Write-Host "Passed: $script:Passed"
        Write-Host "Failed: $script:Failed"
        $script:HttpClient.Dispose()
        exit 1
    }
}

function Test-StatusTransition {
    param(
        [string]$PreviousStatus,
        [string]$NextStatus,
        [string]$Location,
        [string]$Description
    )

    Invoke-Test "Transition $PreviousStatus -> $NextStatus" {
        $response = Invoke-ApiRequest -Method "PUT" `
            -Path "/api/v1/orders/$script:OrderId/status" `
            -Body @{
                status      = $NextStatus
                location    = $Location
                description = $Description
            }

        Assert-ApiStatus $response 200 0
        Assert-Equal $response.Json.data.previous_status $PreviousStatus "previous_status"
        Assert-Equal $response.Json.data.status $NextStatus "status"
    }
}

$timestamp = Get-Date -Format "yyyyMMdd-HHmmss"
$randomSuffix = [Guid]::NewGuid().ToString("N").Substring(0, 4)
$script:WarehouseName = "AcceptanceWarehouse-$timestamp-$randomSuffix"

Invoke-Test "Health check" {
    $response = Invoke-ApiRequest -Method "GET" -Path "/health"
    Assert-ApiStatus $response 200 0
    Assert-Equal $response.Json.data.status "healthy" "health status"
    Assert-True (-not [string]::IsNullOrWhiteSpace($response.RequestId)) `
        "X-Request-ID response header is missing."
}

Invoke-Test "Create warehouse" {
    $response = Invoke-ApiRequest -Method "POST" `
        -Path "/api/v1/warehouses" `
        -Body @{
            name    = $script:WarehouseName
            address = "Acceptance Test Warehouse Address"
            city    = "Acceptance City"
        }

    Assert-ApiStatus $response 201 0
    Assert-True ($response.Json.data.id -gt 0) "Warehouse ID was not returned."
    Assert-Equal $response.Json.data.name $script:WarehouseName "warehouse name"
    $script:WarehouseId = $response.Json.data.id
}

Invoke-Test "List warehouses" {
    $response = Invoke-ApiRequest -Method "GET" -Path "/api/v1/warehouses"
    Assert-ApiStatus $response 200 0
    $warehouses = @($response.Json.data)
    $match = @($warehouses | Where-Object { $_.id -eq $script:WarehouseId })
    Assert-True ($match.Count -ge 1) "Created warehouse was not found in the list."
}

Invoke-Test "Get warehouse" {
    $response = Invoke-ApiRequest -Method "GET" `
        -Path "/api/v1/warehouses/$script:WarehouseId"
    Assert-ApiStatus $response 200 0
    Assert-Equal $response.Json.data.id $script:WarehouseId "warehouse id"
    Assert-Equal $response.Json.data.name $script:WarehouseName "warehouse name"
}

Invoke-Test "Create order" {
    $response = Invoke-ApiRequest -Method "POST" `
        -Path "/api/v1/orders" `
        -Body @{
            warehouse_id    = $script:WarehouseId
            sender_name     = "Acceptance Sender"
            receiver_name   = "Acceptance Receiver"
            receiver_phone  = "000-0000-0000"
            receiver_address = "Acceptance Test Receiver Address"
        }

    Assert-ApiStatus $response 201 0
    Assert-True ($response.Json.data.id -gt 0) "Order ID was not returned."
    Assert-True (-not [string]::IsNullOrWhiteSpace($response.Json.data.tracking_no)) `
        "Tracking number was not returned."
    Assert-Equal $response.Json.data.status "CREATED" "initial order status"
    $script:OrderId = $response.Json.data.id
    $script:TrackingNo = $response.Json.data.tracking_no
}

Invoke-Test "Get order by ID" {
    $response = Invoke-ApiRequest -Method "GET" -Path "/api/v1/orders/$script:OrderId"
    Assert-ApiStatus $response 200 0
    Assert-Equal $response.Json.data.id $script:OrderId "order id"
    Assert-Equal $response.Json.data.tracking_no $script:TrackingNo "tracking number"
    Assert-Equal $response.Json.data.warehouse_id $script:WarehouseId "warehouse id"
    Assert-Equal $response.Json.data.status "CREATED" "order status"
}

Invoke-Test "Get order by tracking number" {
    $encodedTrackingNo = [Uri]::EscapeDataString($script:TrackingNo)
    $response = Invoke-ApiRequest -Method "GET" `
        -Path "/api/v1/orders/tracking/$encodedTrackingNo"
    Assert-ApiStatus $response 200 0
    Assert-Equal $response.Json.data.id $script:OrderId "order id"
    Assert-Equal $response.Json.data.tracking_no $script:TrackingNo "tracking number"
}

Invoke-Test "List filtered orders" {
    $path = "/api/v1/orders?page=1&page_size=10&status=CREATED&warehouse_id=$script:WarehouseId"
    $response = Invoke-ApiRequest -Method "GET" -Path $path
    Assert-ApiStatus $response 200 0
    Assert-Equal $response.Json.data.page 1 "page"
    Assert-Equal $response.Json.data.page_size 10 "page_size"
    Assert-True ($response.Json.data.total -ge 1) "Order total is less than 1."
    $items = @($response.Json.data.items)
    $match = @($items | Where-Object { $_.id -eq $script:OrderId })
    Assert-True ($match.Count -ge 1) "Created order was not found in the filtered list."
}

Invoke-Test "List warehouse orders" {
    $response = Invoke-ApiRequest -Method "GET" `
        -Path "/api/v1/warehouses/$script:WarehouseId/orders?status=CREATED"
    Assert-ApiStatus $response 200 0
    $items = @($response.Json.data.items)
    $match = @($items | Where-Object { $_.id -eq $script:OrderId })
    Assert-True ($match.Count -ge 1) "Created order was not found under its warehouse."
}

Invoke-Test "Get initial tracking event" {
    $response = Invoke-ApiRequest -Method "GET" `
        -Path "/api/v1/orders/$script:OrderId/tracking-events"
    Assert-ApiStatus $response 200 0
    $events = @($response.Json.data)
    Assert-True ($events.Count -ge 1) "Initial tracking event is missing."
    Assert-Equal $events[0].status "CREATED" "initial tracking status"
}

Test-StatusTransition "CREATED" "PICKED_UP" `
    "Acceptance Pickup Point" "Acceptance package collected"
Test-StatusTransition "PICKED_UP" "IN_TRANSIT" `
    "Acceptance Transit Hub" "Acceptance package in transit"
Test-StatusTransition "IN_TRANSIT" "AT_STATION" `
    "Acceptance Delivery Station" "Acceptance package at station"
Test-StatusTransition "AT_STATION" "OUT_FOR_DELIVERY" `
    "Acceptance Delivery Route" "Acceptance package out for delivery"
Test-StatusTransition "OUT_FOR_DELIVERY" "DELIVERED" `
    "Acceptance Delivery Address" "Acceptance package delivered"

Invoke-Test "Verify delivered order" {
    $response = Invoke-ApiRequest -Method "GET" -Path "/api/v1/orders/$script:OrderId"
    Assert-ApiStatus $response 200 0
    Assert-Equal $response.Json.data.status "DELIVERED" "final order status"
}

Invoke-Test "Verify complete tracking history" {
    $response = Invoke-ApiRequest -Method "GET" `
        -Path "/api/v1/orders/$script:OrderId/tracking-events"
    Assert-ApiStatus $response 200 0
    $events = @($response.Json.data)
    $expectedStatuses = @(
        "CREATED",
        "PICKED_UP",
        "IN_TRANSIT",
        "AT_STATION",
        "OUT_FOR_DELIVERY",
        "DELIVERED"
    )
    Assert-Equal $events.Count $expectedStatuses.Count "tracking event count"
    for ($index = 0; $index -lt $expectedStatuses.Count; $index++) {
        Assert-Equal $events[$index].status $expectedStatuses[$index] `
            "tracking status at index $index"
    }
}

Invoke-Test "Reject invalid transition" {
    $response = Invoke-ApiRequest -Method "PUT" `
        -Path "/api/v1/orders/$script:OrderId/status" `
        -Body @{
            status      = "IN_TRANSIT"
            location    = "Acceptance Invalid Location"
            description = "Acceptance invalid terminal transition"
        }
    Assert-ApiStatus $response 409 1004

    $orderResponse = Invoke-ApiRequest -Method "GET" `
        -Path "/api/v1/orders/$script:OrderId"
    Assert-ApiStatus $orderResponse 200 0
    Assert-Equal $orderResponse.Json.data.status "DELIVERED" `
        "order status after rejected transition"
}

Invoke-Test "Get missing order" {
    $missingId = [long]900000000000 + [long](Get-Random -Minimum 100000 -Maximum 999999)
    $response = Invoke-ApiRequest -Method "GET" -Path "/api/v1/orders/$missingId"
    Assert-ApiStatus $response 404 1002
}

Invoke-Test "Reject page zero" {
    $response = Invoke-ApiRequest -Method "GET" -Path "/api/v1/orders?page=0"
    Assert-ApiStatus $response 400 1001
}

Invoke-Test "Reject page size zero" {
    $response = Invoke-ApiRequest -Method "GET" -Path "/api/v1/orders?page_size=0"
    Assert-ApiStatus $response 400 1001
}

Invoke-Test "Reject page size above maximum" {
    $response = Invoke-ApiRequest -Method "GET" -Path "/api/v1/orders?page_size=101"
    Assert-ApiStatus $response 400 1001
}

Write-Host ""
Write-Host "API acceptance completed successfully."
Write-Host "Passed: $script:Passed"
Write-Host "Failed: $script:Failed"
$script:HttpClient.Dispose()
exit 0
