import grpc
from app.features.domain.services.auth.auth_service import AuthService
from app.api.grpc.converters.user_metadata_converter import proto_to_user_session_metadata_entity, user_organization_platform_role_map_entity_to_proto, authentication_config_entity_to_proto
from app.features.domain.entities.auth.user_session_entity import UserSessionMetadataEntity
from app.features.inject.container import Container
from app.resources.strings import *
from grpc_auth_service_client.generated.auth_pb2 import (
    SignUpRequestInput,
    LoginRequestInput,
    JWTResponse,
    LogoutRequestInput,
    LogoutResponse,
    RefreshTokenRequestInput,
    RefreshTokenResponse,
    OrganizationUserByInviteCodeRequest,
    OrganizationUserByInviteCodeResponse,
    IsExistingUserEmailRequest,
    IsExistingUserEmailResponse,
    IsExistingOrganizationNameRequest,
    IsExistingOrganizationNameResponse,
    AuthenticationConfigByInviteCodeRequest,
    AuthenticationConfigByInviteCodeResponse,
    AuthenticationConfigByEmailAndOrganizationNameRequest,
    AuthenticationConfigByEmailAndOrganizationNameResponse,
    OrganizationLogoByEmailAndOrganizationNameRequest,
    OrganizationLogoByEmailAndOrganizationNameResponse,
    ResendVerificationEmailRequest,
    ResendVerificationEmailResponse,
    ResetPasswordRequest,
    ResetPasswordResponse,
    SwitchPersonaRoleRequest,
    LogoutUserByAdminRequest,
    LogoutUserByAdminResponse,
)
from grpc_auth_service_client.generated.auth_pb2_grpc import (
    AuthServiceServicer,
)
from app.config.config import get_app_settings
settings = get_app_settings()

from loguru import logger

# from app.utils.log_context import info, error

class AuthGrpcService(AuthServiceServicer):
    # Class-level singleton container (shared across all requests)
    _container = None

    def __init__(self):
        # Initialize container once at class level
        if AuthGrpcService._container is None:
            AuthGrpcService._container = Container()

    def _get_auth_service(self) -> AuthService:
        """Create a new AuthService instance for each request to avoid session sharing"""
        return AuthGrpcService._container.auth_use_case()

    async def SignUp(
        self,
        request: SignUpRequestInput,
        context: grpc.aio.ServicerContext,
    ) -> JWTResponse:
        try:
            auth_service = self._get_auth_service()
            session_metadata = UserSessionMetadataEntity()
            metadata = dict(context.invocation_metadata())
            user_agent = metadata.get(USER_AGENT_KEY)
            if user_agent:
                session_metadata.browser_info = user_agent
            jwt_resp = await auth_service.sign_up(
                external_access_token=request.access_token if request.access_token else None ,
                email=request.email.lower().strip(),
                password=request.password.strip(),
                session_metadata=session_metadata,
                invite_code=request.invite_code if request.invite_code else None,
                organization_name=request.organization_name.strip(),
                country_id=request.country_id if request.country_id else None,
                phone=request.phone if request.phone else None,
                phone_code=request.phone_code if request.phone_code else None,
                first_name=request.first_name if request.first_name else None,
                last_name=request.last_name if request.last_name else None
            )
            return JWTResponse(
                access_token=jwt_resp.access_token,
                refresh_token=jwt_resp.refresh_token,
                token_type="Bearer",
            )
        except Exception as e:
            logger.error(f"Error in signup: {str(e)}")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return JWTResponse()

    async def Login(
        self,
        request: LoginRequestInput,
        context: grpc.aio.ServicerContext,
    ) -> JWTResponse:
        try:
            auth_service = self._get_auth_service()
            session_metadata = proto_to_user_session_metadata_entity(request.metadata)
            metadata = dict(context.invocation_metadata())
            bundle_id = metadata.get(settings.BUNDLE_ID_KEY)
            if not bundle_id:
                raise Exception("Bundle ID is required")   
            device_fingerprint = request.device_fingerprint if request.device_fingerprint else None
            if not device_fingerprint:
                device_fingerprint = session_metadata.fingerprint
            jwt_resp = await auth_service.login(
                external_access_token=request.access_token if request.access_token else None ,
                email=request.email.lower().strip(),
                password=request.password.strip(),
                session_metadata=session_metadata,
                organization_name=request.organization_name.strip(),
                bundle_id=str(bundle_id),
                invite_code=request.invite_code if request.invite_code else None,
                device_fingerprint=device_fingerprint
            )
            return JWTResponse(
                access_token=jwt_resp.access_token,
                refresh_token=jwt_resp.refresh_token,
                token_type="Bearer",
            )
        except Exception as e:
            logger.bind(error=str(e)).error("Error in login")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return JWTResponse()

    async def ResendVerificationEmail(
        self,
        request: ResendVerificationEmailRequest,
        context: grpc.aio.ServicerContext,
    ) -> ResendVerificationEmailResponse:
        try:
            auth_service = self._get_auth_service()
            metadata = dict(context.invocation_metadata())
            organization_user_id = metadata.get(ORGANIZATION_USER_ID_KEY)
            if not organization_user_id:
                raise Exception(ORGANIZATION_USER_ID_IS_REQUIRED)
            success = await auth_service.resend_verification_email(organization_user_id=organization_user_id)
            return ResendVerificationEmailResponse(success=success)
        except Exception as e:
           logger.bind(error=str(e)).error("Error in resend verification email")
           context.set_code(grpc.StatusCode.INTERNAL)
           context.set_details(str(e))
           return ResendVerificationEmailResponse(success=False)        

    async def ResetPassword(
        self,
        request: ResetPasswordRequest,
        context: grpc.aio.ServicerContext,
    ) -> ResetPasswordResponse:
        try:
            auth_service = self._get_auth_service()
            metadata = dict(context.invocation_metadata())
            organization_user_id = metadata.get(ORGANIZATION_USER_ID_KEY)
            if not organization_user_id:
                raise Exception(ORGANIZATION_USER_ID_IS_REQUIRED)
            success = await auth_service.reset_password(
                organization_user_id=organization_user_id,
                current_password=request.current_password.strip()
            )
            return ResetPasswordResponse(success=success)
        except Exception as e:
            logger.bind(error=str(e)).error("Error in reset password")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return ResetPasswordResponse(success=False)
    
    async def Logout(
        self,
        request: LogoutRequestInput,
        context: grpc.aio.ServicerContext,
    ) -> LogoutResponse:
        try:
            auth_service = self._get_auth_service()
            success = await auth_service.logout(
                request.access_token,
                request.refresh_token
            )
            return LogoutResponse(success=success)
        except Exception as e:
            logger.bind(error=str(e)).error("Error in logout")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return LogoutResponse(success=False)

    async def RefreshToken(
        self,
        request: RefreshTokenRequestInput,
        context: grpc.aio.ServicerContext,
    ) -> RefreshTokenResponse:
        try:
            auth_service = self._get_auth_service()
            jwt_resp = await auth_service.refresh_token(
                request.access_token,
                request.refresh_token
            )
            return RefreshTokenResponse(
                access_token=jwt_resp.access_token,
                refresh_token=jwt_resp.refresh_token,
                token_type="Bearer",
            )
        except Exception as e:
            logger.bind(error=str(e)).error("Error in refresh token")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return RefreshTokenResponse()
    
    async def SwitchPersonaRole(
        self,
        request: SwitchPersonaRoleRequest,
        context: grpc.aio.ServicerContext,
    ) -> JWTResponse:
        try:
            auth_service = self._get_auth_service()
            metadata = dict(context.invocation_metadata())

            organization_user_id = metadata.get(ORGANIZATION_USER_ID_KEY)
            if not organization_user_id:
                raise Exception(ORGANIZATION_USER_ID_IS_REQUIRED)
            
            organization_id = metadata.get(ORGANIZATION_ID_KEY)
            if not organization_id:
                raise Exception(ORGANIZATION_ID_IS_REQUIRED)
            
            user_id = metadata.get(USER_ID_KEY)
            if not user_id:
                raise Exception(USER_ID_IS_REQUIRED)
            
            if not request.persona_role_id:
                raise Exception(PERSONA_ROLE_ID_IS_REQUIRED)
            
            
            jwt_resp = await auth_service.switch_persona_role(
                persona_role_id=int(request.persona_role_id),
                user_id=str(user_id),
                organization_id=str(organization_id),
                organization_user_id=str(organization_user_id),
            )
            return JWTResponse(
                access_token=jwt_resp.access_token,
                refresh_token=jwt_resp.refresh_token,
                token_type="Bearer",
            )
        except Exception as e:
            logger.bind(error=str(e)).error("Error in switch persona role")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return JWTResponse()

    async def OrganizationUserByInviteCode(
        self,
        request: OrganizationUserByInviteCodeRequest,
        context: grpc.aio.ServicerContext,
    ) -> OrganizationUserByInviteCodeResponse:
        try:
            auth_service = self._get_auth_service()
            organization_user = await auth_service.get_organization_user_by_invite_code(
                invite_code=request.invite_code.strip() if request.invite_code else None
            )
            return OrganizationUserByInviteCodeResponse(organization_user=user_organization_platform_role_map_entity_to_proto(organization_user))
        except Exception as e:
            logger.bind(error=str(e)).error("Error in OrganizationUserByInviteCode")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return OrganizationUserByInviteCodeResponse()
        
    async def IsExistingUserEmail(
        self,
        request: IsExistingUserEmailRequest,
        context: grpc.aio.ServicerContext,
    ) -> IsExistingUserEmailResponse:
        try:
            auth_service = self._get_auth_service()
            is_existing = await auth_service.is_existing_user(
                email=request.email.lower().strip()
            )
            return IsExistingUserEmailResponse(is_existing=is_existing)
        except Exception as e:
            logger.bind(error=str(e)).error("Error in IsExistingUserEmail")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return IsExistingUserEmailResponse(is_existing=False)
        
    async def IsExistingOrganizationName(
        self,
        request: IsExistingOrganizationNameRequest,
        context: grpc.aio.ServicerContext,
    ) -> IsExistingOrganizationNameResponse:
        try:
            auth_service = self._get_auth_service()
            is_existing = await auth_service.is_existing_organization(
                organization_name=request.organization_name.strip()
            )
            return IsExistingOrganizationNameResponse(is_existing=is_existing)
        except Exception as e:
            logger.bind(error=str(e)).error("Error in IsExistingOrganizationName")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return IsExistingOrganizationNameResponse(is_existing=False)
        
    async def AuthenticationConfigByInviteCode(
        self,
        request: AuthenticationConfigByInviteCodeRequest,
        context: grpc.aio.ServicerContext,
    ) -> AuthenticationConfigByInviteCodeResponse:
        try:
            auth_service = self._get_auth_service()
            authentication_config, _ = await auth_service.get_authentication_config_by_invite_code(
                invite_code=request.invite_code.strip() if request.invite_code else None
            )
            return AuthenticationConfigByInviteCodeResponse(authentication_config=authentication_config_entity_to_proto(authentication_config))
        except Exception as e:
            logger.bind(error=str(e)).error("Error in AuthenticationConfigByInviteCode")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return AuthenticationConfigByInviteCodeResponse()
        
    async def AuthenticationConfigByEmailAndOrganizationName(
        self,
        request: AuthenticationConfigByEmailAndOrganizationNameRequest,
        context: grpc.aio.ServicerContext,
    ) -> AuthenticationConfigByEmailAndOrganizationNameResponse:
        try:
            auth_service = self._get_auth_service()
            authentication_config, _ = await auth_service.get_authentication_config_by_email_and_organization_name(
                email=request.email.strip(),
                organization_name=request.organization_name.strip()
            )
            return AuthenticationConfigByEmailAndOrganizationNameResponse(authentication_config=authentication_config_entity_to_proto(authentication_config))
        except Exception as e:
            logger.bind(error=str(e)).error("Error in AuthenticationConfigByEmailAndOrganizationName")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return AuthenticationConfigByEmailAndOrganizationNameResponse()
        
    async def OrganizationLogoByEmailAndOrganizationName(
        self,
        request: OrganizationLogoByEmailAndOrganizationNameRequest,
        context: grpc.aio.ServicerContext,
    ) -> OrganizationLogoByEmailAndOrganizationNameResponse:
        try:
            auth_service = self._get_auth_service()
            organization_logo = await auth_service.get_organization_logo_by_email_and_organization_name(
                email=request.email.strip(),
                organization_name=request.organization_name.strip()
            )
            return OrganizationLogoByEmailAndOrganizationNameResponse(organization_logo=organization_logo)
        except Exception as e:
            logger.bind(error=str(e)).error("Error in OrganizationLogoByEmailAndOrganizationName")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return OrganizationLogoByEmailAndOrganizationNameResponse()

    async def LogoutUserByAdmin(
        self,
        request: LogoutUserByAdminRequest,
        context: grpc.aio.ServicerContext,
    ) -> LogoutUserByAdminResponse:
        try:
            auth_service = self._get_auth_service()
            metadata = dict(context.invocation_metadata())
            updated_by = metadata.get(USER_ID_KEY)
            if not updated_by:
                raise Exception(USER_ID_IS_REQUIRED)
            organization_id = metadata.get(ORGANIZATION_ID_KEY)
            if not organization_id:
                raise Exception(ORGANIZATION_ID_IS_REQUIRED)
            api_key = metadata.get(TEMPORAL_API_KEY)
            if not api_key:
                raise Exception(TEMPORAL_API_KEY_IS_REQUIRED)
            if api_key != settings.TEMPORAL_KEY:
                raise Exception(INVALID_TEMPORAL_API_KEY_MESSAGE)
            success = await auth_service.logout_user_by_admin(
                user_ids=list(request.user_ids),
                updated_by=updated_by,
                organization_id=organization_id,
            )
            return LogoutUserByAdminResponse(success=success)
        except Exception as e:
            logger.bind(error=str(e)).error("Error in LogoutUserByAdmin")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(str(e))
            return LogoutUserByAdminResponse(success=False)
