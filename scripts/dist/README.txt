EESLISM Go
==========

建物と設備からなる熱環境制御システムの汎用シミュレーションプログラム EESLISM の
Go 移植版です。この配布物は、展開してすぐに計算を実行できる一式です。

  ソース・説明書: https://github.com/archlabjp/eeslism-go
  入力ファイルの書式: https://github.com/archlabjp/eeslism-go/tree/main/format


中身
----

  eeslism-go(.exe)   実行ファイル(Windows では eeslism-go.exe)
  Base/              基礎データ(--efl で指定するディレクトリ。既定は実行したディレクトリの Base)
    wbmlist.efl          壁体の材料の一覧
    dayweek.efl          曜日の設定
    reflist.efl          冷凍機の圧縮機特性
    pumpfanlst.efl       ポンプ・ファンの部分負荷特性
    supw.efl             給水温度
    tokyo_3column_SI.has 気象データ(東京)
  samples/           入力のサンプル
    simple_room.txt                         1室モデル(1週間)
    simple_room_with_ac.txt                 1室モデル + 空調機
    simple_room_with_pcm.txt                1室モデル + 潜熱蓄熱材(PCM)
    simple_room_with_pv.txt                 1室モデル + 太陽光発電
    standard-plan-no-hcap-PCM-CM-fsolm.txt  標準住宅の年間計算(数秒〜数十秒、出力は約 240MB)
  LICENSE            使用許諾(GNU GPL v2)
  README.txt         このファイル


実行のしかた
------------

1. アーカイブを展開し、展開したフォルダ(eeslism-go_... の名前のフォルダ)に移ります。

   Windows(PowerShell またはコマンドプロンプト):
     cd eeslism-go_<版>_windows_amd64
   Linux・macOS(ターミナル):
     tar xzf eeslism-go_<版>_<OS>_<CPU>.tar.gz
     cd eeslism-go_<版>_<OS>_<CPU>

2. 版を表示して、実行できることを確かめます。

   Windows:        .\eeslism-go.exe --version
   Linux・macOS:   ./eeslism-go --version

3. サンプルを計算します。

   Windows:        .\eeslism-go.exe samples\simple_room.txt
   Linux・macOS:   ./eeslism-go samples/simple_room.txt

   結果は入力ファイルと同じフォルダに、入力ファイル名で始まる .es ファイル
   (例 samples/simple_room_rm.es)として出力されます。

基礎データ(Base)は、既定では「実行したときのカレントディレクトリ」の Base を読みます。
別の場所から実行するときは --efl で Base のパスを指定してください。

   eeslism-go 自分の入力.txt --efl C:\path\to\eeslism-go_<版>_windows_amd64\Base

気象データは Base に置き、入力の GDAT の FILE w=<ファイル名> で指定します。
使い方の詳細は eeslism-go -h と、上記のソースのページを参照してください。

入力にエラーがあると、メッセージのあとに「Press Hit Return Key」と表示されて
止まることがあります(C 版と同じ動作)。Enter キーで終了します。


警告が出て実行できないとき
--------------------------

この実行ファイルにはコード署名をしていないため、OS が警告を出すことがあります。
ダウンロード元が上記の GitHub の Release であることを確かめてから、次の方法で実行してください。

Windows(SmartScreen・「Windows によって PC が保護されました」):
  - 画面の「詳細情報」を押し、「実行」を押します。
  - または、展開する前に zip を右クリック →「プロパティ」→「全般」の下の
    「許可する」にチェックを入れて OK を押してから展開します。
  - PowerShell なら、展開したフォルダで次を実行しても同じです。
      Get-ChildItem -Recurse | Unblock-File

macOS(Gatekeeper・「開発元を検証できないため開けません」など):
  - ターミナルで、展開したフォルダで次を実行して、ダウンロードの印(隔離属性)を外します。
      xattr -dr com.apple.quarantine .
  - または、一度実行して警告が出たあと「システム設定」→「プライバシーとセキュリティ」の
    下の方にある「このまま許可」(または「このまま開く」)を押し、もう一度実行します。
  - Apple シリコン(M1 以降)の Mac は darwin_arm64、Intel の Mac は darwin_amd64 を使います。

Linux:
  - 実行権が無いと言われたら chmod +x eeslism-go を実行します。


チェックサム
------------

Release に添付の checksums.txt に各アーカイブの SHA-256 があります。
  Linux:    sha256sum -c checksums.txt --ignore-missing
  macOS:    shasum -a 256 -c checksums.txt --ignore-missing
  Windows:  Get-FileHash eeslism-go_<版>_windows_amd64.zip
            (表示された値が checksums.txt の値と同じか比べます)
