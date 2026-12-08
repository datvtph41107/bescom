import ApplicationLayout from '~/layouts/ApplicationLayout';
import Home from '~/views/home/Home';
import Directory from '~/views/workspaces/Directory';
import Workbench from '~/views/workspaces/Workbench';
import Library from '~/views/library/Library';
import AuthLayout from '~/layouts/AuthLayout';
import SignIn from '~/views/auth/SignIn';
import SettingsLayout from '~/layouts/SettingsLayout';
import GoogleConnection from '~/views/security/GoogleConnection';
import AccountSettings from '~/views/account/AccountSettings';
import Profile from '~/views/account/Profile';
import TeamList from '~/views/teams/TeamList';
import CreateTeam from '~/views/teams/CreateTeam';
import TeamProfile from '~/views/teams/TeamProfile';
import TeamMembers from '~/views/teams/TeamMembers';
import TeamAccess from '~/views/teams/TeamAccess';
import LeaveTeam from '~/views/teams/LeaveTeam';
import WorkspaceSettings from '~/views/workspaces/WorkspaceSettings';
import TeamWorkspaces from '~/views/teams/TeamWorkspaces';
import DeleteAccount from '~/views/account/DeleteAccount';
import ActiveSessions from '~/views/security/ActiveSessions';
import Notifications from '~/views/account/Notifications';
import ChangeEmail from '~/views/account/ChangeEmail';
import ChangePassword from '~/views/account/ChangePassword';
import { routePrivate } from '~/config/routes.config.ts';
import type { RouteBinding } from './route.types.ts';


export const privateRoutes: RouteBinding[] = [
    { path: routePrivate.home.renderPath, component: Home, layout: ApplicationLayout },
    { path: routePrivate.workspaceDirectory.renderPath, component: Directory, layout: ApplicationLayout },
    { path: routePrivate.personalHome.renderPath, component: Directory, layout: ApplicationLayout },
    { path: routePrivate.teamHome.renderPath, component: Directory, layout: ApplicationLayout },
    { path: routePrivate.personalWork.renderPath, component: Workbench, layout: ApplicationLayout },
    { path: routePrivate.teamWork.renderPath, component: Workbench, layout: ApplicationLayout },
    { path: routePrivate.library.renderPath, component: Library, layout: ApplicationLayout },
    { path: routePrivate.libraryResources.renderPath, component: Library, layout: ApplicationLayout },
    { path: routePrivate.libraryKits.renderPath, component: Library, layout: ApplicationLayout },
    { path: routePrivate.libraryPackages.renderPath, component: Library, layout: ApplicationLayout },
    { path: routePrivate.switchAccount.renderPath, component: SignIn, layout: AuthLayout },
    // Session-bound onboarding
    {
        path: routePrivate.onboarding.renderPath,
        component: Profile,
        layout: AuthLayout,
    },

    // Account and profile
    {
        path: routePrivate.account.renderPath,
        component: AccountSettings,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.profile.renderPath,
        component: Profile,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.notifications.renderPath,
        component: Notifications,
        layout: SettingsLayout,
    },

    // Workspace and teams
    {
        path: routePrivate.workspaces.renderPath,
        component: TeamList,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.personalWorkspace.renderPath,
        component: WorkspaceSettings,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.personalWorkspaceDetail.renderPath,
        component: WorkspaceSettings,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.createTeam.renderPath,
        component: CreateTeam,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.teamProfile.renderPath,
        component: TeamProfile,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.teamMembers.renderPath,
        component: TeamMembers,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.teamAccess.renderPath,
        component: TeamAccess,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.leaveTeam.renderPath,
        component: LeaveTeam,
        layout: SettingsLayout,
    },

    { path: routePrivate.teamWorkspaces.renderPath, component: TeamWorkspaces, layout: SettingsLayout },
    { path: routePrivate.teamWorkspaceDetail.renderPath, component: WorkspaceSettings, layout: SettingsLayout },
    { path: routePrivate.teamWorkspaceAccess.renderPath, component: WorkspaceSettings, layout: SettingsLayout },
    { path: routePrivate.personalWorkspaceAccess.renderPath, component: WorkspaceSettings, layout: SettingsLayout },

    // Account security
    {
        path: routePrivate.activeSessions.renderPath,
        component: ActiveSessions,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.deleteAccount.renderPath,
        component: DeleteAccount,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.changePassword.renderPath,
        component: ChangePassword,
        layout: SettingsLayout,
    },

    // Account connection and email changes
    {
        path: routePrivate.googleLink.renderPath,
        component: GoogleConnection,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.googleUnlink.renderPath,
        component: GoogleConnection,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.changeEmailMailbox.renderPath,
        component: ChangeEmail,
        layout: SettingsLayout,
    },
    {
        path: routePrivate.changeEmail.renderPath,
        component: ChangeEmail,
        layout: SettingsLayout,
    },
];
