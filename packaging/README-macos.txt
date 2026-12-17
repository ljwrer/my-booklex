My BookLex - 使用说明（macOS，Apple Silicon）

1. 解压后把 my-booklex.app 拖到"应用程序"（Applications）文件夹中。
   不需要安装 Python，运行环境已随应用打包。

2. 首次打开时系统可能提示"无法验证开发者"：
   - 在"应用程序"中右键点击 my-booklex.app，选择"打开"，再在弹窗中点击"打开"；
   - 如果提示"应用已损坏，无法打开"，请打开"终端"执行：
     xattr -dr com.apple.quarantine /Applications/my-booklex.app
   本应用未使用 Apple 开发者证书签名，出现该提示属于正常现象。

3. 请勿删除或修改 my-booklex.app 内部文件（应用包内包含 NLP 运行环境）。
   如需卸载，直接删除 my-booklex.app 即可。

4. 运行环境：
   - Apple Silicon Mac（M1 / M2 / M3 / M4 等）
   - macOS 12 或更新版本

5. 使用数据保存在本机：~/Library/Application Support/my-booklex/my-booklex.db
   书籍原文件和提取的文本不会被永久保存。
