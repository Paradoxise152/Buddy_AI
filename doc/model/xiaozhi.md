# XiaoZhi 模块模型文档

本文档描述了 `internal/model/xiaozhi` 包中的数据模型及其作用。
**注意**：本模块下的模型定义均迁移自 XiaoZhi 系统，用于兼容原有业务逻辑。

| 模型名称 | 作用说明 |
| :--- | :--- |
| **AiAgent** | 智能体配置表，定义了智能体的各项模型参数（ASR, LLM, TTS等）及行为配置。 |
| **AiAgentTemplate** | 智能体模板表，用于快速创建智能体的预设配置模板。 |
| **AiAgentChatAudio** | 智能体对话音频表，存储对话过程中产生的音频数据（Opus格式）。 |
| **AiAgentChatHistory** | 智能体对话历史表，记录用户与智能体之间的交互内容（文本/音频ID）。 |
| **AiDevice** | 智能设备表，管理接入系统的硬件设备及其状态（MAC地址、版本等）。 |
| **AiOta** | OTA固件升级包表，管理设备的固件版本及升级文件。 |
| **AiModelConfig** | AI模型配置表，集中管理各类AI模型（ASR/VAD/LLM/TTS）的具体参数配置。 |
| **AiModelProvider** | AI模型供应器表，定义不同模型服务提供商（Provider）的元数据。 |
| **AiRagDataset** | RAG知识库数据集表，管理用于检索增强生成的知识库集合。 |
| **SysDictData** | 系统字典数据表，存储字典的具体键值对数据。 |
| **SysDictType** | 系统字典类型表，定义系统中使用的各种字典类型。 |
| **SysParams** | 系统参数配置表，存储全局性的系统运行参数。 |
| **AiAgentVoicePrint** | 智能体声纹表，记录用于声纹识别的原始音频及来源信息。 |
| **AiVoiceClone** | 声音克隆表，管理用户训练的声音克隆模型及状态。 |
| **AiVoiceprint** | 声纹特征表，存储提取后的声纹特征向量（Embedding）及关联记忆。 |
