# 演示片源署名与核验

片单提供发行方和公开镜像的原址。Blender 开放电影保留对应媒体文件里的片尾字幕。6 部来自 Blender 开放电影项目，其余 7 部来自 Internet Archive 的 Feature Films 和 Prelinger Archives。

## 作品与许可证

| ID | 作品与署名 | 许可 | 作品、媒体与许可出处 |
| --- | --- | --- | --- |
| 301 | Big Buck Bunny © 2008 Blender Foundation / www.bigbuckbunny.org。MP4 为 Janus Kristensen 的 Sunflower 重渲染版。 | [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/) | [Blender 项目和海报](https://studio.blender.org/projects/big-buck-bunny/)、[原版许可](https://peach.blender.org/about/)、[Sunflower 版本署名](https://bbb3d.renderfarming.net/download.html)、[HLS 镜像说明](https://github.com/video-dev/hls.js/blob/master/tests/test-streams.js) |
| 401 | Spring © 2019 Blender Animation Studio，导演 Andy Goralczyk。 | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) | [Blender 项目和海报](https://studio.blender.org/projects/spring/)、[Wikimedia 文件及许可](https://commons.wikimedia.org/wiki/File:Spring_-_Blender_Open_Movie.webm) |
| 101 | Scarlet Street，导演 Fritz Lang。 | [公有领域](https://creativecommons.org/licenses/publicdomain/) | [Internet Archive / Feature Films 条目](https://archive.org/details/scarlet_street_ipod) |
| 201 | Freedom of the American Road，上下两篇由 MPO Productions 制作。 | [公有领域](https://creativecommons.org/licenses/publicdomain/) | [Prelinger Archives 上篇条目](https://archive.org/details/Freedomo1955)、[下篇条目](https://archive.org/details/Freedomo1955_2) |
| 402 | Cosmos Laundromat: First Cycle © 2015 Blender Foundation，导演 Mathieu Auvray。 | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) | [Blender 项目和海报](https://studio.blender.org/projects/cosmos-laundromat/)、[Internet Archive 镜像及许可](https://archive.org/details/CosmosLaundromatFirstCycle) |
| 102 | The General，导演 Buster Keaton、Clyde Bruckman。 | [公有领域标记 1.0](https://creativecommons.org/publicdomain/mark/1.0/) | [Internet Archive 播放条目](https://archive.org/details/TheGeneral1926)、[Feature Films 作品条目](https://archive.org/details/TheGeneral) |
| 302 | Sintel © 2010 Blender Foundation / www.sintel.org，导演 Colin Levy。 | [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/) | [Blender 项目和海报](https://studio.blender.org/projects/sintel/)、[原版许可](https://durian.blender.org/about/)、[官方列出的镜像](https://durian.blender.org/download/) |
| 202 | A Trip Down Market Street Before the Fire，由 Miles Brothers 拍摄。 | [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) | [Prelinger Archives 条目](https://archive.org/details/ATripDownMarketStreet_HD) |
| 403 | Sprite Fright © 2021 Blender Studio，导演 Matthew Luhn、Hjalti Hjálmarsson。 | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) | [Blender 项目和海报](https://studio.blender.org/projects/sprite-fright/)、[804p 镜像及许可](https://archive.org/details/sprite-fright)、[另一镜像及许可](https://archive.org/details/sprite-fright-2021) |
| 103 | Salt of the Earth，导演 Herbert J. Biberman。 | [公有领域标记 1.0](https://creativecommons.org/publicdomain/mark/1.0/) | [Internet Archive / Feature Films 条目](https://archive.org/details/salt-of-the-earth-1954) |
| 303 | Elephants Dream © 2006 Blender Foundation / Netherlands Media Art Institute / www.elephantsdream.org，导演 Bassam Kurdali。 | [CC BY 2.5](https://creativecommons.org/licenses/by/2.5/) | [Blender 项目和海报](https://studio.blender.org/projects/elephants-dream/)、[原版许可](https://orange.blender.org/blog/creative-commons-license-2/)、[官方文件目录](https://download.blender.org/ED/) |
| 203 | Duck and Cover，由 Archer Productions 为美国联邦民防局制作。 | [公有领域](https://creativecommons.org/licenses/publicdomain/) | [Prelinger Archives 条目](https://archive.org/details/DuckandC1951) |
| 204 | Man Against the River，由 Pathé News 制作。 | [公有领域](https://creativecommons.org/licenses/publicdomain/) | [Prelinger Archives 条目](https://archive.org/details/ManAgain1937) |

Archive 影片海报使用对应条目的缩略图。Blender 影片海报使用 Blender Studio 项目页的预览图，适用该站数字内容许可。 [Blender Studio 条款](https://studio.blender.org/terms-and-conditions)

## 媒体可达性

2026-12-04 使用脚本跟随重定向，逐个请求视频和海报的前 4,096 字节。直链检查容器头，HLS 检查主列表、一个子列表及其首个分片。25 个媒体地址均通过，13 张海报均返回 HTTP 206 和图片内容类型。

| ID | 线路或选集 | 检查结果 | 媒体地址 |
| --- | --- | --- | --- |
| 301 | Sunflower 1080p MP4 | 206（4096 B，video/mp4） | [文件](https://distribution.bbb3d.renderfarming.net/video/mp4/bbb_sunflower_1080p_30fps_normal.mp4) |
| 301 | Mux 自适应 HLS | HLS 200，子列表 200，首分片 206（4096 B，application/octet-stream） | [文件](https://test-streams.mux.dev/x36xhzz/x36xhzz.m3u8) |
| 401 | Wikimedia 1080p WebM | 206（4096 B，video/webm） | [文件](https://upload.wikimedia.org/wikipedia/commons/transcoded/a/a5/Spring_-_Blender_Open_Movie.webm/Spring_-_Blender_Open_Movie.webm.1080p.vp9.webm) |
| 401 | Wikimedia 360p MOV | 206（4096 B，video/quicktime） | [文件](https://upload.wikimedia.org/wikipedia/commons/transcoded/a/a5/Spring_-_Blender_Open_Movie.webm/Spring_-_Blender_Open_Movie.webm.360p.mpeg4.mov) |
| 101 | Archive MP4 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/scarlet_street_ipod/Scarlet_Street.mp4) |
| 101 | Archive 512Kb MP4 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/scarlet_street_ipod/Scarlet_Street_512kb.mp4) |
| 201 | Archive MP4 · 第 1 集 · 上篇 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/Freedomo1955/Freedomo1955.mp4) |
| 201 | Archive MP4 · 第 2 集 · 下篇 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/Freedomo1955_2/Freedomo1955_2.mp4) |
| 201 | Archive 512Kb MP4 · 第 1 集 · 上篇 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/Freedomo1955/Freedomo1955_512kb.mp4) |
| 201 | Archive 512Kb MP4 · 第 2 集 · 下篇 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/Freedomo1955_2/Freedomo1955_2_512kb.mp4) |
| 402 | Archive 1080p MP4 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/CosmosLaundromatFirstCycle/Cosmos%20Laundromat%20-%20First%20Cycle%20%281080p%29.mp4) |
| 102 | Archive 720p MP4 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/TheGeneral1926/The_General_1926_720p.mp4) |
| 102 | Archive 512Kb MP4 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/TheGeneral1926/The_General_1926_720p_512kb.mp4) |
| 302 | Blender 1080p MKV | 206（4096 B，application/octet-stream） | [文件](https://download.blender.org/demo/movies/Sintel.2010.1080p.mkv) |
| 302 | RWTH Aachen 1080p 镜像 | 206（4096 B，video/x-matroska） | [文件](https://ftp.halifax.rwth-aachen.de/blender/demo/movies/Sintel.2010.1080p.mkv) |
| 202 | Archive HD MP4 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/ATripDownMarketStreet_HD/ATripDownMarketStreet_HD.mp4) |
| 403 | Archive 804p MP4 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/sprite-fright/Sprite%20Fright%20-%20Open%20Movie%20by%20Blender%20Studio-804p.mp4) |
| 403 | Archive MP4 镜像 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/sprite-fright-2021/Sprite%20Fright%20%282021%29.mp4) |
| 103 | Archive MP4 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/salt-of-the-earth-1954/Salt%20of%20the%20Earth%20%281954%29.mp4) |
| 303 | Blender 720 宽 MOV | 206（4096 B，video/quicktime） | [文件](https://download.blender.org/ED/elephantsdream-720-h264-st-aac.mov) |
| 303 | Blender 480 宽 MOV | 206（4096 B，video/quicktime） | [文件](https://download.blender.org/ED/elephantsdream-480-h264-st-aac.mov) |
| 203 | Archive MP4 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/DuckandC1951/DuckandC1951.mp4) |
| 203 | Archive 512Kb MP4 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/DuckandC1951/DuckandC1951_512kb.mp4) |
| 204 | Archive MP4 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/ManAgain1937/ManAgain1937.mp4) |
| 204 | Archive 512Kb MP4 | 206（4096 B，video/mp4） | [文件](https://archive.org/download/ManAgain1937/ManAgain1937_512kb.mp4) |
