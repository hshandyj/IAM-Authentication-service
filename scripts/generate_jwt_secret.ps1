# JWT Secret Key 生成脚本 (PowerShell - Windows)

Write-Host "===================================" -ForegroundColor Cyan
Write-Host "JWT Secret Key 生成器 (Windows)" -ForegroundColor Cyan
Write-Host "===================================" -ForegroundColor Cyan
Write-Host ""

# 方法 1: 使用 .NET 加密库
Write-Host "方法 1 - 使用 .NET RNGCryptoServiceProvider:" -ForegroundColor Green
$bytes = New-Object byte[] 64
$rng = [System.Security.Cryptography.RNGCryptoServiceProvider]::Create()
$rng.GetBytes($bytes)
$secret1 = [Convert]::ToBase64String($bytes)
Write-Host $secret1
Write-Host ""

# 方法 2: 使用 GUID 组合
Write-Host "方法 2 - 使用 GUID 组合:" -ForegroundColor Green
$guid1 = [guid]::NewGuid().ToString()
$guid2 = [guid]::NewGuid().ToString()
$guid3 = [guid]::NewGuid().ToString()
$combined = "$guid1$guid2$guid3"
$bytes2 = [System.Text.Encoding]::UTF8.GetBytes($combined)
$hasher = [System.Security.Cryptography.SHA256]::Create()
$hash = $hasher.ComputeHash($bytes2)
$secret2 = [Convert]::ToBase64String($hash)
Write-Host $secret2
Write-Host ""

# 方法 3: 复杂随机字符串
Write-Host "方法 3 - 复杂随机字符串:" -ForegroundColor Green
$chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*()_+-=[]{}|;:,.<>?"
$secret3 = -join ((1..64) | ForEach-Object { $chars[(Get-Random -Maximum $chars.Length)] })
Write-Host $secret3
Write-Host ""

Write-Host "===================================" -ForegroundColor Cyan
Write-Host "使用建议：" -ForegroundColor Yellow
Write-Host "1. 选择上面任意一个生成的密钥" -ForegroundColor White
Write-Host "2. PowerShell 设置: " -NoNewline -ForegroundColor White
Write-Host "`$env:JWT_SECRET_KEY=`"生成的密钥`"" -ForegroundColor Green
Write-Host "3. 或添加到 .env 文件中" -ForegroundColor White
Write-Host "4. 绝不要提交到版本控制系统" -ForegroundColor Red
Write-Host "===================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "快速设置环境变量（选择方法1的密钥）：" -ForegroundColor Yellow
Write-Host "`$env:JWT_SECRET_KEY=`"$secret1`"" -ForegroundColor Green
