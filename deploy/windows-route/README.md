# Прототип маршрутизации Windows 11

Клиент направляет HTTPS выбранного домена через узел по приглашению. Перед запуском он запрашивает у узла разрешённые домены, квоты и скорость. Прототип рассчитан на TCP/443 и приложения, которые используют системное разрешение имени. Собственный DNS приложения, сохранённые публичные IP и HTTP/3 требуют отдельной реализации и проверки.

### Панель клиента Windows

В Windows Sandbox сборку панели можно запустить с флагом режима проверки:

~~~powershell
go build -ldflags '-H=windowsgui' -o bin/client-windows-preview.exe ./cmd/proxy
# В Windows Sandbox после копирования сборки:
.\client-windows-preview.exe client -windows-route-preview
~~~

В карточке «Системный маршрут · Windows» откройте приглашение, выберите домен и нажмите «Включить маршрут». Карточка показывает подтверждённого владельца и остаток квоты. Перед проверкой напрямую отключите маршрут в карточке. Если клиент был аварийно закрыт, повторный запуск обнаружит оставшуюся запись и предложит восстановить доступ явным выключением.

При включении предварительной версии клиент блокирует прямой TCP и UDP к найденным HTTPS-адресам домена до записи в `hosts`. Источники адресов — системный DNS и используемый для этой проверки DoH Cloudflare для Firefox, включая адресные подсказки HTTPS. Правила Windows Firewall сохраняются при аварийном завершении клиента и удаляются при ручном выключении. На общем IP CDN блокировка может затронуть другой сайт. Охват ограничен адресами, найденными на момент включения, и портом 443.

При смене DNS-адреса после включения маршрута новый адрес может пройти мимо этих правил. В Windows Sandbox открытый Firefox со строгим DoH получил новый IP `speed.cloudflare.com` и открыл сайт напрямую при обрыве шлюза. При повторном прогоне с исключением `speed.cloudflare.com` из DoH Firefox пользовался локальным мостом до сбоя и блокировал сайт после сбоя. Контрольный сайт `example.com` сохранил DoH и получил HTTP 200. Исключение действует в настроенном профиле Firefox. Приложения со своим DNS или сохранённым IP могут обойти текущий маршрут.

### Управляемые приложения в обычной Windows

Откройте «Я клиент» на главном экране Exitnode. Выберите приглашение, сайт и приложения в карточке маршрута. Настройте указанный локальный HTTPS-прокси и его учётные данные в приложениях. Панель работает с обычными правами. При включении и выключении Windows запрашивает UAC для защитных правил текущей учётной записи. Если отклонить запрос, маршрут сохраняет прежнее состояние.

### Управляемые приложения в Windows Sandbox

В панели клиента Windows импортируйте приглашение, выберите сайт и добавьте один или несколько файлов `.exe` в «Защищённые приложения». Закрепите показанный в карточке прокси в настройках выбранных приложений и нажмите «Включить маршрут». Кнопка «Выключить маршрут» снимает правила. После аварийного закрытия список программ, ограниченных сохранёнными правилами, появится при следующем запуске панели. Настройки прокси внутри сторонних приложений задаются в самих приложениях.

Для отдельной проверки из командной строки:

Соберите `go build -o bin/windows-route.exe ./cmd/windows-route`. Запускайте команду в Windows Sandbox с приглашением владельца и одним или несколькими `-managed-app`, каждый с полным путём к программе. Например:

~~~powershell
.\windows-route.exe -run -domain speed.cloudflare.com -invite-file .\invite.json -managed-app 'C:\Program Files\Mozilla Firefox\firefox.exe' -managed-app 'C:\Windows\System32\curl.exe'
~~~

Укажите в выбранных приложениях HTTP-прокси `127.0.0.1:17894` для HTTPS. В этом режиме принимается HTTPS CONNECT с именем домена на порту 443. Выбранный домен всегда идёт через узел по приглашению. Остальные HTTPS-домены обслуживает тот же локальный прокси через обычное соединение компьютера. Firefox может сохранить DoH. Указанные программы ограничиваются правилами брандмауэра для IPv4 и IPv6. Программы без поддержки прокси в список добавлять не следует, иначе они потеряют прямой доступ.

Правила остаются после остановки процесса. Чтобы вернуть обычный доступ, остановите `windows-route.exe`, верните настройки прокси у выбранных приложений и запустите `.\windows-route.exe -remove-managed-rules`. Команда работает только в Windows Sandbox.

### Проверка в Windows Sandbox

1. Соберите клиент командой go build ниже. Создайте папки input и report. Скопируйте в input файл smoke.ps1, оба бинарника и экспортированное тестовое приглашение владельца в формате JSON (invite.json в UTF-8 без BOM). Для приглашения должен быть разрешён speed.cloudflare.com.
2. Запишите в input\expected-sha256.txt хеш публичного IPv4, который видит Cloudflare при прямом запросе с машины владельца. Команды ниже вычисляют его без вывода самого IP.
3. Сохраните приведённый XML в C:\ExitnodeSandbox\test.wsb и откройте этот файл. Результаты появятся в report\result.json. После закрытия песочницы удалите invite.json из временной папки.

~~~powershell
go build -o 'C:\ExitnodeSandbox\input\windows-route.exe' ./cmd/windows-route
go build -o 'C:\ExitnodeSandbox\input\https-probe.exe' ./deploy/windows-route
$trace = curl.exe --noproxy '*' -4 -fsS --max-time 8 https://speed.cloudflare.com/cdn-cgi/trace
$line = @($trace | Where-Object { $_ -match '^ip=[0-9.]+$' })
if ($LASTEXITCODE -ne 0 -or $line.Count -ne 1) { throw 'No owner IP in Cloudflare trace' }
$address = [Text.Encoding]::ASCII.GetBytes($line[0].Substring(3))
$sha = [Security.Cryptography.SHA256]::Create()
try {
    $hash = [BitConverter]::ToString($sha.ComputeHash($address)).Replace('-', '')
    [IO.File]::WriteAllText('C:\ExitnodeSandbox\input\expected-sha256.txt', $hash)
} finally {
    $sha.Dispose()
}
~~~

~~~xml
<Configuration>
  <vGPU>Disable</vGPU>
  <Networking>Enable</Networking>
  <ClipboardRedirection>Disable</ClipboardRedirection>
  <MappedFolders>
    <MappedFolder>
      <HostFolder>C:\ExitnodeSandbox\input</HostFolder>
      <SandboxFolder>C:\exitnode-input</SandboxFolder>
      <ReadOnly>true</ReadOnly>
    </MappedFolder>
    <MappedFolder>
      <HostFolder>C:\ExitnodeSandbox\report</HostFolder>
      <SandboxFolder>C:\exitnode-report</SandboxFolder>
      <ReadOnly>false</ReadOnly>
    </MappedFolder>
  </MappedFolders>
  <LogonCommand>
    <Command>powershell.exe -NoProfile -ExecutionPolicy RemoteSigned -File C:\exitnode-input\smoke.ps1</Command>
  </LogonCommand>
</Configuration>
~~~

Тест отправляет запрос отдельным HTTPS-клиентом Go через системное разрешение имени. Клиент проверяет сертификат сайта и работает без настроек прокси. Он сверяет IP выхода со значением с машины владельца, блокирует связь моста со шлюзом в гостевой системе и повторяет запросы к выбранному и контрольному сайтам. Затем восстанавливает связь, останавливает мост и восстанавливает гостевой файл hosts.
