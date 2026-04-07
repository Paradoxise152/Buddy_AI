I will implement the Voice Management Service as requested. The implementation will follow the existing project architecture (Layered Architecture: API -> Service -> Repo -> Model).

### 1. Repository Layer

* **Create** **`internal/repo/ai_model_config_repo.go`**: Implement `AiModelConfigRepo` to access `AiModelConfig` data. This is necessary to validate `TtsModelID` as per your logic requirements.

* **Use Existing** **`internal/repo/ai_tts_voice_repo.go`**: Reuse the existing repository for `AiTtsVoice`.

### 2. Service Layer

* **Create** **`internal/service/xiaozhi/voice_service.go`**: Implement business logic.

  * **Dependencies**: `AiTtsVoiceRepo` and `AiModelConfigRepo`.

  * **Logic**:

    * `Create`/`Update`: Validate that `TtsModelID` exists in `AiModelConfig` and `ModelType` is 'TTS'.

    * `List`: Support pagination and filtering.

    * `Delete`/`Get`: Standard operations.

### 3. API Layer (DTOs & Handlers)

* **Create DTOs**:

  * `internal/api/v1/DTO/request/voice_request.go`: Define `CreateVoiceRequest`, `UpdateVoiceRequest`, `ListVoiceRequest`.

  * `internal/api/v1/DTO/response/voice_response.go`: Define `VoiceResponse`.

* **Create Handler**:

  * `internal/api/v1/manage/voice.go`: Implement HTTP handlers (controllers) for the voice endpoints.

### 4. Router Layer

* **Create** **`internal/router/manage/router.go`**: Register the voice management routes (e.g., `/api/v1/manage/voice`).

### Implementation Steps

1. Create `AiModelConfigRepo`.
2. Define Request/Response DTOs.
3. Implement `VoiceService` with validation logic.
4. Implement API Handlers.
5. Register Routes.
6. Generate Test of Repos , services, apis, And convrage >= 80

   <br />

