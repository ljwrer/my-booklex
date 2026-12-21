UNSUPPORTED_FORMAT = "UNSUPPORTED_FORMAT"
FILE_READ_ERROR = "FILE_READ_ERROR"
TEXT_EXTRACTION_ERROR = "TEXT_EXTRACTION_ERROR"
NLP_PROCESSING_ERROR = "NLP_PROCESSING_ERROR"
INVALID_REQUEST = "INVALID_REQUEST"
NO_WORD_FOUND = "NO_WORD_FOUND"
INTERNAL_ERROR = "INTERNAL_ERROR"


class AnalysisError(Exception):
    """Error with a protocol error code and a user-facing message."""

    def __init__(self, code: str, message: str):
        super().__init__(message)
        self.code = code
        self.message = message
