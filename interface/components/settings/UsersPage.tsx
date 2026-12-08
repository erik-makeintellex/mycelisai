"use client";

import React, { useEffect, useMemo, useState } from "react";
import {
    AccessManagementTier, DirectoryUser, IdentityMode, ManagedUser, PrincipalType, ProductEdition,
    STARTER_DIRECTORY_USERS, SharedAgentSpecificityOwner, UserMePayload, UserRole,
    extractData, extractErrorMessage, mapDirectoryUser, readJsonSafe,
    toAccessManagementTier, toIdentityMode, toPrincipalType, toProductEdition, toRole, toSharedAgentSpecificityOwner,
} from "./usersTypes";
import UsersAccessPostureSection from "./UsersAccessPostureSection";
import UsersDirectorySection from "./UsersDirectorySection";

export default function UsersPage() {
    const [users, setUsers] = useState<ManagedUser[]>(STARTER_DIRECTORY_USERS);
    const [name, setName] = useState("");
    const [email, setEmail] = useState("");
    const [role, setRole] = useState<UserRole>("viewer");
    const [remoteAllowed, setRemoteAllowed] = useState(false);
    const [syncing, setSyncing] = useState(false);
    const [notice, setNotice] = useState<string | null>(null);
    const [currentUser, setCurrentUser] = useState<ManagedUser | null>(null);
    const [accessManagementTier, setAccessManagementTier] = useState<AccessManagementTier>("release");
    const [productEdition, setProductEdition] = useState<ProductEdition>("self_hosted_release");
    const [identityMode, setIdentityMode] = useState<IdentityMode>("local_only");
    const [sharedAgentSpecificityOwner, setSharedAgentSpecificityOwner] = useState<SharedAgentSpecificityOwner>("root_admin");
    const [principalType, setPrincipalType] = useState<PrincipalType>("local_admin");
    const [authSource, setAuthSource] = useState("local_api_key");
    const [effectiveRole, setEffectiveRole] = useState<UserRole>("owner");
    const [breakGlass, setBreakGlass] = useState(false);
    const [savingAccessModel, setSavingAccessModel] = useState(false);
    const [directoryLoading, setDirectoryLoading] = useState(false);
    const [directoryPersisted, setDirectoryPersisted] = useState(false);
    const [directoryDegraded, setDirectoryDegraded] = useState(false);

    const activeCount = useMemo(() => users.filter((u) => u.status === "active").length, [users]);
    const currentUserRole = currentUser?.role ?? "owner";
    const showsEnterpriseDirectory = accessManagementTier === "enterprise";
    const canManageEnterpriseDirectory = showsEnterpriseDirectory && currentUserRole === "owner";
    const canManageAccessModel = false;

    const handleDirectoryError = (status: number, payload: unknown, forbiddenMsg: string, fallbackMsg: string) => {
        if (status === 503) {
            setDirectoryPersisted(false);
            setDirectoryDegraded(true);
        }
        setNotice(status === 403 ? forbiddenMsg : extractErrorMessage(payload, fallbackMsg));
    };

    const handleDirectoryUnreachable = (fallbackMsg: string) => {
        setDirectoryPersisted(false);
        setDirectoryDegraded(true);
        setNotice(fallbackMsg);
    };

    const loadEnterpriseDirectory = async () => {
        setDirectoryLoading(true);
        try {
            const res = await fetch("/api/v1/identity/users", { cache: "no-store" });
            const payload = await readJsonSafe(res);
            if (!res.ok) {
                setDirectoryPersisted(false);
                setDirectoryDegraded(true);
                handleDirectoryError(res.status, payload, "Owner access is required to read the persisted identity directory.", "Identity directory database is unavailable; showing degraded fallback view.");
                return;
            }
            const dirData = extractData<{ persistence?: string; users?: DirectoryUser[] }>(payload);
            if (dirData && Array.isArray(dirData.users)) {
                setUsers(dirData.users.map(mapDirectoryUser));
                setDirectoryPersisted(true);
                setDirectoryDegraded(false);
            }
        } catch {
            handleDirectoryUnreachable("Identity directory service is unreachable; showing degraded fallback view.");
        } finally {
            setDirectoryLoading(false);
        }
    };

    const refreshCurrentUser = async () => {
        setSyncing(true);
        try {
            const res = await fetch("/api/v1/user/me", { cache: "no-store" });
            if (!res.ok) return;
            const me = extractData<UserMePayload>(await res.json());
            const meID = me?.id || "me";
            const meName = me?.name || me?.email || "Current User";
            const meEmail = me?.email || "me@local";
            const meRole = toRole(me?.role || "owner");
            const meRemoteAllowed = meRole === "owner";
            const settings = me?.settings || {};
            const resolvedTier = toAccessManagementTier(settings.access_management_tier);
            setEffectiveRole(toRole(me?.effective_role || me?.role || "owner"));
            setPrincipalType(toPrincipalType(me?.principal_type));
            setAuthSource(String(me?.auth_source || "local_api_key").trim().toLowerCase() || "local_api_key");
            setBreakGlass(Boolean(me?.break_glass));
            setAccessManagementTier(resolvedTier);
            setProductEdition(toProductEdition(settings.product_edition));
            setIdentityMode(toIdentityMode(settings.identity_mode));
            setSharedAgentSpecificityOwner(toSharedAgentSpecificityOwner(settings.shared_agent_specificity_owner));
            const selfUser: ManagedUser = { id: meID, name: meName, email: meEmail, role: meRole, remoteAllowed: meRemoteAllowed, status: "active" };
            setCurrentUser(selfUser);
            setUsers((prev) => (prev.some((u) => u.id === meID) ? prev.map((u) => (u.id === meID ? selfUser : u)) : [selfUser, ...prev]));
            if (resolvedTier === "enterprise" && meRole === "owner") {
                await loadEnterpriseDirectory();
            }
        } catch {
            // best-effort sync; keep local UI usable when endpoint is unavailable
        } finally {
            setSyncing(false);
        }
    };

    useEffect(() => {
        refreshCurrentUser();
    }, []);

    const createUser = async () => {
        const trimmedName = name.trim();
        const trimmedEmail = email.trim();
        if (!trimmedName || !trimmedEmail) return;
        try {
            const res = await fetch("/api/v1/identity/users", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ name: trimmedName, email: trimmedEmail, role, status: "active" }),
            });
            const payload = await readJsonSafe(res);
            if (!res.ok) {
                handleDirectoryError(res.status, payload, "Access denied: owner role is required to add directory users.", "Could not save user to the persisted identity directory.");
                return;
            }
            const created = extractData<DirectoryUser>(payload);
            const matches = Boolean(created && typeof created.id === "string" && created.email?.trim().toLowerCase() === trimmedEmail.toLowerCase());
            if (matches && created) {
                const mapped = { ...mapDirectoryUser(created), remoteAllowed: toRole(created.role || role) === "owner" || remoteAllowed };
                setUsers((prev) => [...prev.filter((u) => u.id !== mapped.id), mapped]);
                setDirectoryPersisted(true);
                setDirectoryDegraded(false);
                setNotice("User saved to the persisted identity directory.");
            } else {
                setUsers((prev) => [...prev, { id: `local-${Date.now()}`, name: trimmedName, email: trimmedEmail, role, remoteAllowed, status: "active" }]);
                setNotice("Added to this session's local directory view.");
            }
            setName("");
            setEmail("");
            setRole("viewer");
            setRemoteAllowed(false);
        } catch {
            handleDirectoryUnreachable("Identity directory service is unreachable; user was not saved.");
        }
    };

    const updateUser = async (id: string, patch: Partial<ManagedUser>) => {
        if (patch.name === undefined && patch.role === undefined && patch.status === undefined) {
            setUsers((prev) => prev.map((u) => (u.id === id ? { ...u, ...patch } : u)));
            return;
        }
        const body: Record<string, string> = {};
        if (patch.name !== undefined) body.name = patch.name;
        if (patch.role !== undefined) body.role = patch.role;
        if (patch.status !== undefined) body.status = patch.status;
        try {
            const res = await fetch(`/api/v1/identity/users/${encodeURIComponent(id)}`, {
                method: "PATCH",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(body),
            });
            const payload = await readJsonSafe(res);
            if (!res.ok) {
                handleDirectoryError(res.status, payload, "Access denied: owner role is required to update directory users.", "Could not update user in the persisted identity directory.");
                return;
            }
            const updated = extractData<DirectoryUser>(payload);
            setUsers((prev) =>
                prev.map((u) =>
                    u.id !== id
                        ? u
                        : updated && updated.id === id
                          ? { ...mapDirectoryUser(updated), remoteAllowed: patch.remoteAllowed ?? u.remoteAllowed }
                          : { ...u, ...patch },
                ),
            );
            setNotice("User directory entry updated.");
        } catch {
            handleDirectoryUnreachable("Identity directory service is unreachable; changes were not saved.");
        }
    };

    const removeUser = async (id: string) => {
        try {
            const res = await fetch(`/api/v1/identity/users/${encodeURIComponent(id)}`, { method: "DELETE" });
            const payload = await readJsonSafe(res);
            if (!res.ok) {
                handleDirectoryError(res.status, payload, "Access denied: owner role is required to remove directory users.", "Could not remove user from the persisted identity directory.");
                return;
            }
            setUsers((prev) => prev.filter((u) => u.id !== id));
            setNotice("User removed from the persisted identity directory.");
        } catch {
            handleDirectoryUnreachable("Identity directory service is unreachable; user was not removed.");
        }
    };

    const saveAccessModel = async () => {
        if (!canManageAccessModel) return;
        const nextTier: AccessManagementTier = productEdition === "self_hosted_release" ? "release" : "enterprise";
        setSavingAccessModel(true);
        setNotice(null);
        try {
            const res = await fetch("/api/v1/user/settings", {
                method: "PUT",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({
                    access_management_tier: nextTier,
                    product_edition: productEdition,
                    identity_mode: identityMode,
                    shared_agent_specificity_owner: sharedAgentSpecificityOwner,
                }),
            });
            if (!res.ok) {
                throw new Error("save failed");
            }
            setAccessManagementTier(nextTier);
            setNotice("Deployment access model saved for this environment owner view.");
        } catch {
            setNotice("Could not save the deployment access model. Keep using the current review posture until the backend is reachable.");
        } finally {
            setSavingAccessModel(false);
        }
    };

    return (
        <div className="space-y-6">
            <UsersAccessPostureSection
                productEdition={productEdition}
                setProductEdition={setProductEdition}
                identityMode={identityMode}
                setIdentityMode={setIdentityMode}
                sharedAgentSpecificityOwner={sharedAgentSpecificityOwner}
                setSharedAgentSpecificityOwner={setSharedAgentSpecificityOwner}
                principalType={principalType}
                authSource={authSource}
                effectiveRole={effectiveRole}
                breakGlass={breakGlass}
                canManageAccessModel={canManageAccessModel}
                savingAccessModel={savingAccessModel}
                saveAccessModel={saveAccessModel}
                accessManagementTier={accessManagementTier}
                syncing={syncing}
                refreshCurrentUser={refreshCurrentUser}
                currentUser={currentUser}
                currentUserRole={currentUserRole}
                showsEnterpriseDirectory={showsEnterpriseDirectory}
            />
            <UsersDirectorySection
                canManageEnterpriseDirectory={canManageEnterpriseDirectory}
                showsEnterpriseDirectory={showsEnterpriseDirectory}
                activeCount={activeCount}
                users={users}
                name={name}
                setName={setName}
                email={email}
                setEmail={setEmail}
                role={role}
                setRole={setRole}
                remoteAllowed={remoteAllowed}
                setRemoteAllowed={setRemoteAllowed}
                createUser={createUser}
                updateUser={updateUser}
                removeUser={removeUser}
                notice={notice}
                directoryLoading={directoryLoading}
                directoryPersisted={directoryPersisted}
                directoryDegraded={directoryDegraded}
            />
        </div>
    );
}
