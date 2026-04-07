# 计划：启动时同步 ai_tts_voice 与 asp_tts_voice_extra

- 现状梳理：定位 ai_tts_voice 与 asp_tts_voice_extra 的模型、仓储与初始化流程。
- 同步设计：在服务启动流程中加入同步步骤，扫描 ai_tts_voice，补齐 asp_tts_voice_extra 缺失记录（幂等）。
- 代码实现：新增同步函数与调用点，确保事务与日志记录清晰。
- 校验：本地运行/检查相关逻辑，确保不会影响原有 CRUD 行为。
