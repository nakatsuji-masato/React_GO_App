# REACT+GO Webアプリケーション開発用パッケージ

## 何をするもの？

React + Go言語の組み合わせでバイナリ化したWebアプリケーションを開発できるパッケージ  
フロントエンドをReact、バックエンド(API含む)をGo言語で構成している

```
-00.dist				バイナリ/DB出力用ディレクトリ
	L win.exe			実行バイナリ
-01.frontend			フロントエンド用ソース(React)
	L public
	L src
		L config
		L css
		L lib
		L models
		L pages
		L index.tsx
	L package.json
-02.backend				バックエンド用ソース(Go言語)
```

## インストール直後の設定

まずフロント環境で必要なnpmパッケージをインストール

```
$ cd 01.frontend
$ npm i
```

あとは下記でReact+Go言語療法のビルドがそれぞれ実施される  
下記コマンドはビルド完了後に00.distディレクトリ内にバイナリファイル(windowsの場合はwin.exe)が作成され  
そのバイナリが自動実行される  
(Windows用なので他のOSは別途コマンドを実施)

```
$ npm run view
```

あとはコンソール上のURLをブラウザで開く

## ログイン画面サンプルについて

ログイン画面サンプルでのデフォルトユーザーのIDPWは下記  
※ あくまでサンプル用なのでそのまま使うのは厳禁！

|||
|:--|:--|
|user|admin|
|pass|12345|

初回起動前は何もアカウント情報は入っていないので  
``02.backend\src\db2\init\init.go``にある  
下記コードのオミットを解除する

```go
// 初期段階の場合は初期管理アカウントをInsert
/*
	m_account.Insert(m_account.TableData{
		User:     "admin",
		Password: "12345",
    	Email:    "test@gmail.com",
	})
*/
```